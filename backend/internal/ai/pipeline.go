package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	pkgai "github.com/yourusername/ai-hot/backend/packages/ai"
	"github.com/yourusername/ai-hot/backend/internal/model"
	"gorm.io/gorm"
)

const selectedThreshold = 70

// ProcessItem 执行单条 item 的 AI 处理管线：
// 1. 从 DB 读取 title + raw_content
// 2. 并发调用摘要生成和评分分类
// 3. score >= 70 时生成推荐理由，is_selected=true；否则 is_selected=false，reason=NULL
// 4. 写回 DB：status=DONE，processed_at=now()
func ProcessItem(
	ctx context.Context,
	db *gorm.DB,
	summaryProvider pkgai.Provider,
	scoringProvider pkgai.Provider,
	reasonProvider pkgai.Provider,
	itemID string,
) error {
	var item model.Item
	if err := db.WithContext(ctx).Select("id, title, raw_content, status").
		First(&item, "id = ?", itemID).Error; err != nil {
		return fmt.Errorf("fetch item %s: %w", itemID, err)
	}

	title := item.Title
	content := ""
	if item.RawContent != nil {
		content = *item.RawContent
	}

	var (
		summaryErr  error
		scoreErr    error
		summary     string
		scoreResult ScoreResult
		wg          sync.WaitGroup
	)

	wg.Add(2)
	go func() {
		defer wg.Done()
		summary, summaryErr = GenerateSummary(ctx, summaryProvider, title, content)
	}()
	go func() {
		defer wg.Done()
		scoreResult, scoreErr = ScoreAndClassify(ctx, scoringProvider, title, content)
	}()
	wg.Wait()

	if summaryErr != nil {
		return fmt.Errorf("generate summary: %w", summaryErr)
	}
	if scoreErr != nil {
		return fmt.Errorf("score and classify: %w", scoreErr)
	}

	tagsJSON, err := json.Marshal(scoreResult.Tags)
	if err != nil {
		return fmt.Errorf("marshal tags: %w", err)
	}

	now := time.Now()
	updates := map[string]any{
		"summary":      summary,
		"category":     scoreResult.Category,
		"score":        scoreResult.Score,
		"tags":         tagsJSON,
		"status":       "DONE",
		"processed_at": now,
		"is_selected":  false,
		"reason":       nil,
	}

	if scoreResult.Score >= selectedThreshold {
		reason, err := GenerateReason(ctx, reasonProvider, title, summary)
		if err != nil {
			return fmt.Errorf("generate reason: %w", err)
		}
		updates["is_selected"] = true
		updates["reason"] = reason
	}

	if err := db.WithContext(ctx).Model(&model.Item{}).Where("id = ?", itemID).
		Updates(updates).Error; err != nil {
		return fmt.Errorf("update item %s: %w", itemID, err)
	}
	return nil
}

// MarkItemFailed 将 item 标记为 FAILED 并记录错误信息，用于重试超限路径。
func MarkItemFailed(ctx context.Context, db *gorm.DB, itemID string, errMsg string) error {
	return db.WithContext(ctx).Model(&model.Item{}).Where("id = ?", itemID).Updates(map[string]any{
		"status":    "FAILED",
		"error_msg": errMsg,
	}).Error
}
