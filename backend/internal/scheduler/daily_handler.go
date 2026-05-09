package scheduler

import (
	"context"
	"fmt"
	"time"

	"github.com/hibiken/asynq"
	aipipe "github.com/yourusername/ai-hot/backend/internal/ai"
	pkgai "github.com/yourusername/ai-hot/backend/packages/ai"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// HandleDailyGenerate 返回 daily:generate 队列的 Asynq task handler。
// 以前一天（Asia/Shanghai 日期）为时间窗口调用 GenerateDaily。
// notifier 为 nil 时跳过推送。
func HandleDailyGenerate(db *gorm.DB, provider pkgai.Provider, notifier aipipe.DailyNotifier) asynq.HandlerFunc {
	return func(ctx context.Context, t *asynq.Task) error {
		loc, err := time.LoadLocation("Asia/Shanghai")
		if err != nil {
			return fmt.Errorf("load timezone: %w", err)
		}
		// 触发时间为当天 02:00 CST，前一天日期用于时间窗口。
		yesterday := time.Now().In(loc).AddDate(0, 0, -1).Format("2006-01-02")

		daily, err := aipipe.GenerateDaily(ctx, db, provider, notifier, yesterday)
		if err != nil {
			zap.L().Error("日报生成失败", zap.String("date", yesterday), zap.Error(err))
			return err
		}
		if daily == nil {
			zap.L().Info("日报生成跳过：无 DONE 条目", zap.String("date", yesterday))
			return nil
		}
		zap.L().Info("日报生成成功", zap.String("date", daily.Date), zap.String("id", daily.ID))
		return nil
	}
}
