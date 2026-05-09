package scheduler

import (
	"fmt"
	"time"

	"github.com/hibiken/asynq"
)

// NewScheduler 创建并注册四个周期任务的 Asynq Scheduler，使用 Asia/Shanghai 时区。
// 任务列表：
//   - fetch:rss       每 15 分钟执行一次
//   - fetch:web       每 1 小时执行一次
//   - fetch:compensate 每 5 分钟执行一次（补偿孤立 PENDING 条目）
//   - daily:generate  每日 02:00 CST（UTC 18:00）执行
// NewScheduler 创建并注册四个周期任务的 Asynq Scheduler，使用 Asia/Shanghai 时区。
// 每个任务显式设置 MaxRetry(3)，避免依赖 Asynq 默认的 25 次重试。
func NewScheduler(redisOpt asynq.RedisConnOpt) (*asynq.Scheduler, error) {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return nil, fmt.Errorf("加载时区: %w", err)
	}
	s := asynq.NewScheduler(redisOpt, &asynq.SchedulerOpts{Location: loc})

	tasks := []struct {
		spec string
		task *asynq.Task
	}{
		{"@every 15m", asynq.NewTask(TaskFetchRSS, nil)},
		{"@every 1h", asynq.NewTask(TaskFetchWeb, nil)},
		{"@every 5m", asynq.NewTask(TaskFetchCompensate, nil)},
		// CST 02:00：Scheduler 使用 Asia/Shanghai 时区，直接用本地时间。
		{"0 2 * * *", asynq.NewTask(TaskDailyGenerate, nil)},
	}
	for _, t := range tasks {
		if _, err := s.Register(t.spec, t.task, asynq.MaxRetry(3)); err != nil {
			return nil, fmt.Errorf("注册任务 %s: %w", t.task.Type(), err)
		}
	}
	return s, nil
}
