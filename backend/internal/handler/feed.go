package handler

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/feeds"
	"github.com/yourusername/ai-hot/backend/internal/model"
	"gorm.io/gorm"
)

const feedContentType = "application/rss+xml; charset=utf-8"

// FeedSelected 输出精选 items 最新 50 条的 RSS 2.0 Feed。
func (h *Handler) FeedSelected(c *gin.Context) {
	items, err := fetchFeedItems(c.Request.Context(), h.db, true, 50) //nolint:contextcheck
	if err != nil {
		h.logger.Error("FeedSelected 查询失败", errorField(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	renderRSS(c, "AI HOT 精选", "https://aihot.example.com", "AI 领域精选资讯", items)
}

// FeedAll 输出全部 items 最新 50 条的 RSS 2.0 Feed。
func (h *Handler) FeedAll(c *gin.Context) {
	items, err := fetchFeedItems(c.Request.Context(), h.db, false, 50)
	if err != nil {
		h.logger.Error("FeedAll 查询失败", errorField(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	renderRSS(c, "AI HOT 全部", "https://aihot.example.com", "AI 领域全部资讯", items)
}

// FeedDaily 输出最新 30 期日报的 RSS 2.0 Feed。
func (h *Handler) FeedDaily(c *gin.Context) {
	ds, err := h.daily.List(c.Request.Context(), 30)
	if err != nil {
		h.logger.Error("FeedDaily 查询失败", errorField(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	renderDailyRSS(c, ds)
}

// fetchFeedItems 从 DB 查询 items，selected=true 时只返回精选。
func fetchFeedItems(ctx context.Context, db *gorm.DB, selectedOnly bool, limit int) ([]model.Item, error) {
	query := db.WithContext(ctx).Model(&model.Item{})
	if selectedOnly {
		query = query.Where("is_selected = ?", true)
	}
	var items []model.Item
	if err := query.Order("published_at DESC").Limit(limit).Find(&items).Error; err != nil {
		return nil, fmt.Errorf("查询 feed items: %w", err)
	}
	return items, nil
}

// renderRSS 将 items 列表渲染为 RSS 2.0 并写入响应。
func renderRSS(c *gin.Context, title, link, desc string, items []model.Item) {
	feed := &feeds.Feed{
		Title:       title,
		Link:        &feeds.Link{Href: link},
		Description: desc,
		Created:     time.Now(),
	}

	for _, item := range items {
		summary := ""
		if item.Summary != nil {
			summary = *item.Summary
		}
		feed.Items = append(feed.Items, &feeds.Item{
			Title:       item.Title,
			Link:        &feeds.Link{Href: item.URL},
			Description: summary,
			Created:     item.PublishedAt,
		})
	}

	rss, err := feed.ToRss()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "rss generation failed"})
		return
	}
	c.Data(http.StatusOK, feedContentType, []byte(rss))
}

// renderDailyRSS 将日报列表渲染为 RSS 2.0 并写入响应。
func renderDailyRSS(c *gin.Context, ds []model.Daily) {
	feed := &feeds.Feed{
		Title:       "AI HOT 日报",
		Link:        &feeds.Link{Href: "https://aihot.example.com/feed/daily"},
		Description: "AI 领域每日精选日报",
		Created:     time.Now(),
	}

	for _, d := range ds {
		feed.Items = append(feed.Items, &feeds.Item{
			Title:       "AI HOT 日报 " + d.Date,
			Link:        &feeds.Link{Href: "https://aihot.example.com/daily/" + d.Date},
			Description: "日报 " + d.Date,
			Created:     d.GeneratedAt,
		})
	}

	rss, err := feed.ToRss()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "rss generation failed"})
		return
	}
	c.Data(http.StatusOK, feedContentType, []byte(rss))
}
