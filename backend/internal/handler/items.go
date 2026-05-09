package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/ai-hot/backend/internal/service"
)

// ItemsResponse 是 GET /api/public/items 的响应体。
type ItemsResponse struct {
	Items      interface{} `json:"items"`
	NextCursor *string     `json:"next_cursor"`
}

// ListItems 解析查询参数并调用 ItemsService 返回分页结果。
func (h *Handler) ListItems(c *gin.Context) {
	p := service.ListItemsParams{
		Mode:       c.Query("mode"),
		Category:   c.Query("category"),
		SourceType: c.Query("source_type"),
		Q:          c.Query("q"),
		Cursor:     c.Query("cursor"),
	}

	if sinceStr := c.Query("since"); sinceStr != "" {
		t, err := time.Parse(time.RFC3339, sinceStr)
		if err == nil {
			p.Since = &t
		}
	}

	if takeStr := c.Query("take"); takeStr != "" {
		if n, err := strconv.Atoi(takeStr); err == nil {
			p.Take = n
		}
	}

	result, err := h.items.ListItems(c.Request.Context(), p)
	if err != nil {
		h.logger.Error("ListItems failed", errorField(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, ItemsResponse{
		Items:      result.Items,
		NextCursor: result.NextCursor,
	})
}
