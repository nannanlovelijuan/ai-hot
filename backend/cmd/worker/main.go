package main

import (
	"os"

	"github.com/hibiken/asynq"
)

func main() {
	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://localhost:6379"
	}
	opt, err := asynq.ParseRedisURI(redisURL)
	if err != nil {
		panic(err)
	}
	srv := asynq.NewServer(opt, asynq.Config{
		Concurrency: 10,
	})
	mux := asynq.NewServeMux()
	if err := srv.Run(mux); err != nil {
		panic(err)
	}
}
