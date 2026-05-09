package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/hibiken/asynq"
	pkgai "github.com/yourusername/ai-hot/backend/packages/ai"
	"github.com/yourusername/ai-hot/backend/internal/scheduler"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	dsn := requireEnv("DB_DSN")
	redisURL := requireEnv("REDIS_URL")
	deepseekKey := requireEnv("DEEPSEEK_API_KEY")

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}

	opt, err := asynq.ParseRedisURI(redisURL)
	if err != nil {
		log.Fatalf("parse redis: %v", err)
	}

	// 三个 Provider 默认使用 DeepSeek，可通过环境变量覆盖。
	summaryProvider := mustProvider("SUMMARY_PROVIDER", "deepseek", deepseekKey, "SUMMARY_MODEL", "deepseek-chat")
	scoringProvider := mustProvider("SCORING_PROVIDER", "deepseek", deepseekKey, "SCORING_MODEL", "deepseek-chat")
	reasonProvider := mustProvider("REASON_PROVIDER", "deepseek", deepseekKey, "REASON_MODEL", "deepseek-chat")
	dailyProvider := mustProvider("DAILY_PROVIDER", "deepseek", deepseekKey, "DAILY_MODEL", "deepseek-chat")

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
	mux.HandleFunc(scheduler.TaskAIProcess, scheduler.HandleAIProcess(db, summaryProvider, scoringProvider, reasonProvider))
	mux.HandleFunc(scheduler.TaskDailyGenerate, scheduler.HandleDailyGenerate(db, dailyProvider))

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

// requireEnv 读取必要环境变量，缺失时立即退出。
func requireEnv(name string) string {
	v := os.Getenv(name)
	if v == "" {
		fmt.Fprintf(os.Stderr, "缺少必要环境变量: %s\n", name)
		os.Exit(1)
	}
	return v
}

// envOr 读取环境变量，缺失时返回默认值。
func envOr(name, defaultVal string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return defaultVal
}

// mustProvider 从环境变量创建 AI Provider，失败时退出进程。
func mustProvider(providerEnv, defaultProvider, apiKey, modelEnv, defaultModel string) pkgai.Provider {
	providerName := envOr(providerEnv, defaultProvider)
	model := envOr(modelEnv, defaultModel)
	p, err := pkgai.New(providerName, apiKey, model)
	if err != nil {
		log.Fatalf("create provider %s: %v", providerName, err)
	}
	return p
}
