package scheduler

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hibiken/asynq"
	aipipe "github.com/yourusername/ai-hot/backend/internal/ai"
	pkgai "github.com/yourusername/ai-hot/backend/packages/ai"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// HandleAIProcess 返回 ai:process 队列的 Asynq task handler。
// 解析 payload 中的 itemID，调用 pipeline.ProcessItem 完成 AI 处理；
// 在最终失败路径（retryCount >= maxRetry）将 item 标记为 FAILED。
func HandleAIProcess(db *gorm.DB, summaryProvider, scoringProvider, reasonProvider pkgai.Provider) asynq.HandlerFunc {
	return func(ctx context.Context, t *asynq.Task) error {
		var payload AIProcessPayload
		if err := json.Unmarshal(t.Payload(), &payload); err != nil {
			// payload 格式错误不可重试，直接跳过重试。
			return fmt.Errorf("%w: unmarshal ai:process payload: %v", asynq.SkipRetry, err)
		}

		err := aipipe.ProcessItem(ctx, db, summaryProvider, scoringProvider, reasonProvider, payload.ItemID)
		if err != nil {
			retryCount, _ := asynq.GetRetryCount(ctx)
			maxRetry, _ := asynq.GetMaxRetry(ctx)
			if retryCount >= maxRetry {
				// 已达最大重试次数，写回 FAILED 状态，错误不再上报 Asynq。
				if markErr := aipipe.MarkItemFailed(ctx, db, payload.ItemID, err.Error()); markErr != nil {
					zap.L().Error("写回 FAILED 状态失败", zap.String("item_id", payload.ItemID), zap.Error(markErr))
				}
				zap.L().Error("ai:process 最终失败，已标记 FAILED", zap.String("item_id", payload.ItemID), zap.Error(err))
				return fmt.Errorf("%w: %v", asynq.SkipRetry, err)
			}
			zap.L().Warn("ai:process 处理失败，将重试",
				zap.String("item_id", payload.ItemID),
				zap.Int("retry_count", retryCount),
				zap.Int("max_retry", maxRetry),
				zap.Error(err),
			)
			return err
		}

		zap.L().Info("ai:process 处理成功", zap.String("item_id", payload.ItemID))
		return nil
	}
}
