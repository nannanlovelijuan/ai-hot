package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// NewLogger 创建生产级结构化 logger。
func NewLogger() *zap.Logger {
	logger, _ := zap.NewProduction()
	return logger
}

// Logger 使用 zap 记录每次请求的 method、path、status、latency。
func Logger(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		latencyMs := time.Since(start).Milliseconds()
		logger.Info("request",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.Int64("latency_ms", latencyMs),
		)
	}
}
