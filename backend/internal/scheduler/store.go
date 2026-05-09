// Package scheduler 负责任务调度、去重入库和 Asynq 队列管理。
package scheduler

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/yourusername/ai-hot/backend/internal/fetcher"
	"github.com/yourusername/ai-hot/backend/internal/model"
	"gorm.io/gorm"
)

// TaskAIProcess 是 AI 处理任务的队列名称。
const TaskAIProcess = "ai:process"

// AIProcessPayload 是推送给 ai:process 任务的载荷。
type AIProcessPayload struct {
	ItemID string `json:"item_id"`
}

// DedupeStore 封装去重写入和任务入队逻辑。
type DedupeStore struct {
	db    *gorm.DB
	queue *asynq.Client
}

// NewDedupeStore 创建 DedupeStore，同时初始化 Asynq client。
func NewDedupeStore(db *gorm.DB, redisOpt asynq.RedisConnOpt) *DedupeStore {
	return &DedupeStore{db: db, queue: asynq.NewClient(redisOpt)}
}

// SaveItems 用 INSERT IGNORE 批量写入 items 表，返回实际新增的 item ID 列表。
// 幂等依赖 items.url 唯一索引，重复 URL 被 IGNORE 跳过，不计入返回值。
func (s *DedupeStore) SaveItems(ctx context.Context, sourceID string, items []fetcher.RawItem) ([]string, error) {
	now := time.Now()
	// 先更新 source 的最后抓取时间，与本次抓取动作绑定。
	if err := s.db.WithContext(ctx).Model(&model.Source{}).Where("id = ?", sourceID).
		Update("last_fetched_at", now).Error; err != nil {
		return nil, fmt.Errorf("update last_fetched_at: %w", err)
	}

	var newIDs []string
	for _, item := range items {
		id := uuid.New().String()
		mediaJSON, _ := json.Marshal(item.MediaURLs)
		result := s.db.WithContext(ctx).Exec(`
			INSERT IGNORE INTO items
			  (id, title, url, source_id, source_name, source_avatar, published_at, discovered_at, raw_content, media_urls, status)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'PENDING')`,
			id, item.Title, item.URL, item.SourceID, item.SourceName, item.SourceAvatar,
			item.PublishedAt, now, item.RawContent, string(mediaJSON),
		)
		if result.Error != nil {
			return newIDs, fmt.Errorf("insert item %s: %w", item.URL, result.Error)
		}
		if result.RowsAffected > 0 {
			newIDs = append(newIDs, id)
		}
	}
	return newIDs, nil
}

// EnqueueAIProcess 将新增条目逐一推入 ai:process 队列（default 队列，立即执行）。
func (s *DedupeStore) EnqueueAIProcess(ctx context.Context, itemIDs []string) error {
	for _, id := range itemIDs {
		payload, _ := json.Marshal(AIProcessPayload{ItemID: id})
		task := asynq.NewTask(TaskAIProcess, payload, asynq.MaxRetry(3))
		if _, err := s.queue.EnqueueContext(ctx, task); err != nil {
			return fmt.Errorf("enqueue ai:process %s: %w", id, err)
		}
	}
	return nil
}

// UpdateSourceError 将错误信息写回 source.last_error，供运营排查。
// 此方法只做 best-effort 写入，不返回错误。
func (s *DedupeStore) UpdateSourceError(ctx context.Context, sourceID, errMsg string) {
	s.db.WithContext(ctx).Model(&model.Source{}).Where("id = ?", sourceID).
		Update("last_error", errMsg)
}
