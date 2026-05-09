package main

import (
	"log"
	"os"
	"time"

	"github.com/hibiken/asynq"
	"github.com/yourusername/ai-hot/backend/internal/scheduler"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "root:password@tcp(localhost:3306)/aihot?charset=utf8mb4&parseTime=True&loc=Local"
	}
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://localhost:6379"
	}

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}

	opt, err := asynq.ParseRedisURI(redisURL)
	if err != nil {
		log.Fatalf("parse redis: %v", err)
	}

	store := scheduler.NewDedupeStore(db, opt)

	srv := asynq.NewServer(opt, asynq.Config{
		Concurrency: 10,
		Queues: map[string]int{
			"default": 6,
			"fetch":   3,
		},
		// 指数退避策略：第 1/2/3 次分别等待 1s/5s/30s，超过后固定 30s。
		RetryDelayFunc: func(n int, _ error, _ *asynq.Task) time.Duration {
			delays := []time.Duration{1 * time.Second, 5 * time.Second, 30 * time.Second}
			if n < len(delays) {
				return delays[n]
			}
			return 30 * time.Second
		},
	})

	mux := asynq.NewServeMux()
	mux.HandleFunc(scheduler.TaskFetchRSS, scheduler.HandleFetchRSS(db, store))
	mux.HandleFunc(scheduler.TaskFetchWeb, scheduler.HandleFetchWeb(db, store))
	mux.HandleFunc(scheduler.TaskFetchCompensate, scheduler.HandleCompensate(db, store))
	// daily:generate handler 由 add-ai-pipeline（Wave 2）实现；此处注册 stub 避免 Asynq 将任务标记为 unrecognized 后进入重试/死信队列。
	mux.HandleFunc(scheduler.TaskDailyGenerate, scheduler.HandleDailyGenerateStub())

	// 启动周期调度器，在独立 goroutine 中运行；调度器退出视为不可恢复错误。
	sched, err := scheduler.NewScheduler(opt)
	if err != nil {
		log.Fatalf("初始化 scheduler: %v", err)
	}
	go func() {
		if err := sched.Run(); err != nil {
			log.Fatalf("scheduler: %v", err)
		}
	}()

	if err := srv.Run(mux); err != nil {
		log.Fatalf("worker: %v", err)
	}
}
