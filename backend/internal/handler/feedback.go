package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/yourusername/ai-hot/backend/internal/model"
)

type createFeedbackRequest struct {
	Content string  `json:"content"`
	Contact *string `json:"contact"`
}

// CreateFeedback 接收用户反馈并写入 feedback 表。
func (h *Handler) CreateFeedback(c *gin.Context) {
	var req createFeedbackRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	contentLen := len(req.Content)
	if contentLen < 1 || contentLen > 2000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "content must be between 1 and 2000 bytes"})
		return
	}

	if req.Contact != nil && len(*req.Contact) > 200 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "contact must be at most 200 bytes"})
		return
	}

	ip := c.ClientIP()
	fb := model.Feedback{
		ID:        uuid.New().String(),
		Content:   req.Content,
		Contact:   req.Contact,
		CreatedAt: time.Now(),
		IP:        &ip,
	}

	if err := h.db.WithContext(c.Request.Context()).Create(&fb).Error; err != nil {
		h.logger.Error("CreateFeedback 写入失败", errorField(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "感谢您的反馈"})
}
