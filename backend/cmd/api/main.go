package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/yourusername/ai-hot/backend/internal/handler"
	"github.com/yourusername/ai-hot/backend/internal/middleware"
	"github.com/yourusername/ai-hot/backend/internal/service"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dbDSN := os.Getenv("DB_DSN")
	if dbDSN == "" {
		dbDSN = "root:root@tcp(127.0.0.1:3306)/aihot?charset=utf8mb4&parseTime=True&loc=Local"
	}

	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://localhost:6379/0"
	}

	// 初始化 GORM MySQL
	db, err := gorm.Open(mysql.Open(dbDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}

	// 初始化 Redis client
	redisOpts, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Fatalf("解析 REDIS_URL 失败: %v", err)
	}
	rdb := redis.NewClient(redisOpts)

	// 初始化 logger
	logger := middleware.NewLogger()
	defer logger.Sync() //nolint:errcheck

	// 构造 service 层
	itemsSvc := service.NewItemsService(db, rdb)
	dailySvc := service.NewDailyService(db, rdb)
	feedSvc := service.NewFeedService(db)
	feedbackSvc := service.NewFeedbackService(db)

	// 构造 handler
	h := handler.NewHandler(logger, itemsSvc, dailySvc, feedSvc, feedbackSvc)

	r := gin.New()
	r.Use(middleware.CORS())
	r.Use(middleware.Logger(logger))

	// 健康检查
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Public API 路由（全局 APIRateLimit）
	api := r.Group("/api", middleware.APIRateLimit())
	{
		api.GET("/public/items", h.ListItems)
		api.GET("/public/daily", h.GetLatestDaily)
		api.GET("/public/daily/:date", h.GetDailyByDate)
		api.GET("/public/dailies", h.ListDailies)
		api.POST("/feedback", h.CreateFeedback)
	}

	// 图片代理（独立限流）
	r.GET("/api/img-proxy", middleware.ImgProxyRateLimit(), h.ImageProxy)

	// RSS Feed
	r.GET("/feed", h.FeedSelected)
	r.GET("/feed/all", h.FeedAll)
	r.GET("/feed/daily", h.FeedDaily)

	// RSS 别名 → 301 重定向
	r.GET("/rss", func(c *gin.Context) { c.Redirect(http.StatusMovedPermanently, "/feed") })
	r.GET("/feed.xml", func(c *gin.Context) { c.Redirect(http.StatusMovedPermanently, "/feed") })
	r.GET("/rss.xml", func(c *gin.Context) { c.Redirect(http.StatusMovedPermanently, "/feed") })

	if err := r.Run(":" + port); err != nil {
		log.Fatalf("启动服务失败: %v", err)
	}
}
