package scheduler

import (
	"time"

	"github.com/hibiken/asynq"
)

// NewScheduler 创建并注册四个周期任务的 Asynq Scheduler，使用 Asia/Shanghai 时区。
// 任务列表：
//   - fetch:rss       每 15 分钟执行一次
//   - fetch:web       每 1 小时执行一次
//   - fetch:compensate 每 5 分钟执行一次（补偿孤立 PENDING 条目）
//   - daily:generate  每日 02:00 CST（UTC 18:00）执行
func NewScheduler(redisOpt asynq.RedisConnOpt) *asynq.Scheduler {
	loc, _ := time.LoadLocation("Asia/Shanghai")
	s := asynq.NewScheduler(redisOpt, &asynq.SchedulerOpts{Location: loc})

	s.Register("@every 15m", asynq.NewTask(TaskFetchRSS, nil))
	s.Register("@every 1h", asynq.NewTask(TaskFetchWeb, nil))
	s.Register("@every 5m", asynq.NewTask(TaskFetchCompensate, nil))
	// CST 02:00 = UTC 18:00，对应 cron "0 18 * * *"。
	// Scheduler 使用 Asia/Shanghai 时区，因此直接用本地时间 "0 2 * * *"。
	s.Register("0 2 * * *", asynq.NewTask(TaskDailyGenerate, nil))

	return s
}
