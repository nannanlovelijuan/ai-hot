package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	pkgai "github.com/yourusername/ai-hot/backend/packages/ai"
	"github.com/yourusername/ai-hot/backend/internal/model"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// DailySectionItem 是日报 section 中的单条条目。
type DailySectionItem struct {
	ItemID  string `json:"item_id"`
	Title   string `json:"title"`
	Source  string `json:"source"`
	Summary string `json:"summary"`
	URL     string `json:"url"`
	Score   int    `json:"score"`
}

// DailySection 是日报中按 category 分组的区块。
type DailySection struct {
	Category string             `json:"category"`
	Title    string             `json:"title"`
	Digest   string             `json:"digest,omitempty"`
	Items    []DailySectionItem `json:"items"`
}

// DailyContent 是写入 daily.content 的 JSON 结构。
type DailyContent struct {
	Sections []DailySection `json:"sections"`
}

var categoryTitles = map[string]string{
	"ai-models":   "AI 模型",
	"ai-products": "AI 产品",
	"industry":    "行业动态",
	"paper":       "学术论文",
	"tip":         "实用技巧",
}

// categoryOrder 控制 sections 排列顺序。
var categoryOrder = []string{"ai-models", "ai-products", "industry", "paper", "tip"}

// dailyItemRow 是查询 done items 时使用的中间结构。
type dailyItemRow struct {
	ID         string
	Title      string
	URL        string
	SourceName *string
	Summary    *string
	Category   *string
	Score      *uint8
}

// DailyNotifier 是日报写入成功后的推送接口；nil 表示不推送。
type DailyNotifier interface {
	SendDailyReport(daily *model.Daily) error
}

// GenerateDaily 读取前一天 CST 时间窗口内 status='DONE' 的全部条目，
// 按 category 分组并发生成各 section，写入 daily 表（INSERT IGNORE 防重复）。
// 无任何 DONE 条目时返回 nil（跳过生成）。写入成功后调用 notifier（若非 nil）。
func GenerateDaily(ctx context.Context, db *gorm.DB, provider pkgai.Provider, notifier DailyNotifier, date string) (*model.Daily, error) {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return nil, fmt.Errorf("load timezone: %w", err)
	}

	// 解析目标日期（前一天）
	t, err := time.ParseInLocation("2006-01-02", date, loc)
	if err != nil {
		return nil, fmt.Errorf("parse date %s: %w", date, err)
	}
	windowStart := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
	windowEnd := windowStart.Add(24*time.Hour - time.Second)

	var rows []dailyItemRow
	if err := db.WithContext(ctx).
		Model(&model.Item{}).
		Select("id, title, url, source_name, summary, category, score").
		Where("status = 'DONE' AND published_at BETWEEN ? AND ?", windowStart, windowEnd).
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("query done items: %w", err)
	}

	if len(rows) == 0 {
		return nil, nil
	}

	// 按 category 分组
	grouped := make(map[string][]dailyItemRow)
	for _, r := range rows {
		if r.Category == nil {
			continue
		}
		grouped[*r.Category] = append(grouped[*r.Category], r)
	}

	type sectionResult struct {
		idx      int
		section  DailySection
		hasItems bool
		err      error
	}

	resultCh := make(chan sectionResult, len(categoryOrder))
	var wg sync.WaitGroup

	for i, cat := range categoryOrder {
		items := grouped[cat]
		if len(items) == 0 {
			continue
		}
		wg.Add(1)
		go func(idx int, category string, catItems []dailyItemRow) {
			defer wg.Done()
			section, err := buildSectionWithDigest(ctx, provider, category, catItems)
			resultCh <- sectionResult{idx: idx, section: section, hasItems: true, err: err}
		}(i, cat, items)
	}

	go func() {
		wg.Wait()
		close(resultCh)
	}()

	sectionMap := make(map[int]DailySection)
	for r := range resultCh {
		if r.err != nil {
			zap.L().Error("日报 section 生成失败", zap.Error(r.err))
			continue
		}
		if r.hasItems {
			sectionMap[r.idx] = r.section
		}
	}

	var sections []DailySection
	for i, cat := range categoryOrder {
		if sec, ok := sectionMap[i]; ok {
			_ = cat
			sections = append(sections, sec)
		}
	}

	if len(sections) == 0 {
		return nil, nil
	}

	content, err := json.Marshal(DailyContent{Sections: sections})
	if err != nil {
		return nil, fmt.Errorf("marshal daily content: %w", err)
	}

	daily := model.Daily{
		ID:          uuid.New().String(),
		Date:        date,
		GeneratedAt: time.Now(),
		WindowStart: windowStart,
		WindowEnd:   windowEnd,
		Content:     content,
	}

	// 冲突时（同日已存在）静默跳过，不覆盖现有日报。
	if err := db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&daily).Error; err != nil {
		return nil, fmt.Errorf("insert daily: %w", err)
	}

	if notifier != nil {
		if err := notifier.SendDailyReport(&daily); err != nil {
			zap.L().Error("飞书推送失败", zap.String("date", daily.Date), zap.Error(err))
		}
	}

	return &daily, nil
}

// buildSectionWithDigest 先将条目转为 DailySection，再调用 AI 生成 2-3 句中文摘要（Digest）。
// AI 失败时不阻断日报生成，仅记录日志。
func buildSectionWithDigest(ctx context.Context, provider pkgai.Provider, category string, items []dailyItemRow) (DailySection, error) {
	section := buildSection(category, items)

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("以下是「%s」类别今日 %d 条 AI 资讯，请用 2-3 句中文总结本类别的主要动态：\n\n", section.Title, len(items)))
	for i, it := range items {
		summary := ""
		if it.Summary != nil {
			summary = *it.Summary
		}
		sb.WriteString(fmt.Sprintf("%d. %s\n%s\n\n", i+1, it.Title, summary))
	}

	digest, err := provider.Chat(ctx, []pkgai.Message{{Role: "user", Content: sb.String()}})
	if err != nil {
		zap.L().Warn("日报 section 摘要生成失败", zap.String("category", category), zap.Error(err))
		return section, nil
	}
	section.Digest = strings.TrimSpace(digest)
	return section, nil
}

// buildSection 将 dailyItemRow 列表转换为 DailySection，不调用 AI。
func buildSection(category string, items []dailyItemRow) DailySection {
	sectionItems := make([]DailySectionItem, 0, len(items))
	for _, it := range items {
		sourceName := ""
		if it.SourceName != nil {
			sourceName = *it.SourceName
		}
		summary := ""
		if it.Summary != nil {
			summary = *it.Summary
		}
		score := 0
		if it.Score != nil {
			score = int(*it.Score)
		}
		sectionItems = append(sectionItems, DailySectionItem{
			ItemID:  it.ID,
			Title:   it.Title,
			Source:  sourceName,
			Summary: summary,
			URL:     it.URL,
			Score:   score,
		})
	}
	return DailySection{
		Category: category,
		Title:    categoryTitles[category],
		Items:    sectionItems,
	}
}
