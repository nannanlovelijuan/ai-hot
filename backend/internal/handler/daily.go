package handler

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/ai-hot/backend/internal/service"
)

var dateRegexp = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// GetLatestDaily 返回最新一期日报；日报不存在时返回 404。
func (h *Handler) GetLatestDaily(c *gin.Context) {
	d, err := h.daily.GetLatest(c.Request.Context())
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "no daily found"})
			return
		}
		h.logger.Error("GetLatestDaily failed", errorField(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, d)
}

// GetDailyByDate 按 :date 路径参数返回对应日报；格式非 YYYY-MM-DD 返回 400。
func (h *Handler) GetDailyByDate(c *gin.Context) {
	date := c.Param("date")
	if !dateRegexp.MatchString(date) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "date must be in YYYY-MM-DD format"})
		return
	}

	d, err := h.daily.GetByDate(c.Request.Context(), date)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "daily not found"})
			return
		}
		h.logger.Error("GetDailyByDate failed", errorField(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, d)
}

// ListDailies 返回日报摘要列表（不含 content），take 默认 30。
func (h *Handler) ListDailies(c *gin.Context) {
	take := 30
	if takeStr := c.Query("take"); takeStr != "" {
		if n, err := strconv.Atoi(takeStr); err == nil && n > 0 {
			take = n
		}
	}

	ds, err := h.daily.List(c.Request.Context(), take)
	if err != nil {
		h.logger.Error("ListDailies failed", errorField(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"dailies": ds})
}
