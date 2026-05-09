package scheduler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/hibiken/asynq"
	"github.com/yourusername/ai-hot/backend/internal/fetcher"
	"github.com/yourusername/ai-hot/backend/internal/model"
	"gorm.io/gorm"
)

const (
	// TaskFetchRSS 是 RSS 批量抓取任务名。
	TaskFetchRSS = "fetch:rss"
	// TaskFetchWeb 是 Web 批量抓取任务名。
	TaskFetchWeb = "fetch:web"
	// TaskFetchCompensate 是扫描孤立 PENDING 条目并重新入队的补偿任务名。
	TaskFetchCompensate = "fetch:compensate"
	// TaskDailyGenerate 是每日摘要生成任务名。
	TaskDailyGenerate = "daily:generate"
)

// HandleFetchRSS 返回处理 fetch:rss 任务的 handler：
// 从 DB 读取所有 enabled 的 RSS source，逐一抓取并写入去重存储。
func HandleFetchRSS(db *gorm.DB, store *DedupeStore) asynq.HandlerFunc {
	f := fetcher.NewRSSFetcher()
	return func(ctx context.Context, t *asynq.Task) error {
		return handleFetch(ctx, db, store, f, "RSS")
	}
}

// HandleFetchWeb 返回处理 fetch:web 任务的 handler：
// 从 DB 读取所有 enabled 的 WEB source，逐一抓取并写入去重存储。
func HandleFetchWeb(db *gorm.DB, store *DedupeStore) asynq.HandlerFunc {
	f := fetcher.NewWebFetcher()
	return func(ctx context.Context, t *asynq.Task) error {
		return handleFetch(ctx, db, store, f, "WEB")
	}
}

// handleFetch 是 RSS 和 WEB 抓取任务的共用逻辑。
// 单个 source 的失败会写回 last_error 并继续处理其余 source，不中断整体任务。
func handleFetch(ctx context.Context, db *gorm.DB, store *DedupeStore, f fetcher.Fetcher, sourceType string) error {
	var sources []model.Source
	if err := db.WithContext(ctx).Where("type = ? AND enabled = true", sourceType).Find(&sources).Error; err != nil {
		return fmt.Errorf("query sources: %w", err)
	}

	for _, src := range sources {
		var cfg map[string]string
		if err := json.Unmarshal(src.Config, &cfg); err != nil {
			store.UpdateSourceError(ctx, src.ID, err.Error())
			continue
		}

		fs := fetcher.Source{
			ID:     src.ID,
			Type:   src.Type,
			Name:   src.Name,
			Config: cfg,
		}

		items, err := f.Fetch(ctx, fs)
		if err != nil {
			store.UpdateSourceError(ctx, src.ID, err.Error())
			continue
		}

		newIDs, err := store.SaveItems(ctx, src.ID, items)
		if err != nil {
			store.UpdateSourceError(ctx, src.ID, err.Error())
			continue
		}

		// 入队失败不中断整体；补偿任务会扫描孤立的 PENDING 条目重新入队。
		if err := store.EnqueueAIProcess(ctx, newIDs); err != nil {
			_ = err
		}
	}
	return nil
}

// HandleCompensate 返回处理 fetch:compensate 任务的 handler：
// 扫描 discovered_at 超过 10 分钟仍处于 PENDING 状态的条目（最多 100 条），
// 重新推入 ai:process 队列，补偿因入队失败导致的孤立条目。
func HandleCompensate(db *gorm.DB, store *DedupeStore) asynq.HandlerFunc {
	return func(ctx context.Context, t *asynq.Task) error {
		var items []model.Item
		if err := db.WithContext(ctx).
			Where("status = 'PENDING' AND discovered_at < NOW() - INTERVAL 10 MINUTE").
			Limit(100).
			Select("id").
			Find(&items).Error; err != nil {
			return fmt.Errorf("compensate query: %w", err)
		}

		ids := make([]string, len(items))
		for i, it := range items {
			ids[i] = it.ID
		}
		return store.EnqueueAIProcess(ctx, ids)
	}
}

// HandleDailyGenerateStub 是 daily:generate 的占位 handler。
// 实际生成逻辑由 add-ai-pipeline（Wave 2）实现；此处仅记录日志并成功返回，
// 防止 Asynq 将任务标记为 unrecognized 后进入无限重试链路。
func HandleDailyGenerateStub() asynq.HandlerFunc {
	return func(ctx context.Context, t *asynq.Task) error {
		log.Println("[daily:generate] stub handler: AI pipeline 尚未实现，跳过本次日报生成")
		return nil
	}
}
