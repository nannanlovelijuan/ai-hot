package service

import (
	"context"
	"fmt"

	"github.com/yourusername/ai-hot/backend/internal/model"
	"gorm.io/gorm"
)

// FeedbackService 处理用户反馈存储。
type FeedbackService struct {
	db *gorm.DB
}

// NewFeedbackService 构造 FeedbackService。
func NewFeedbackService(db *gorm.DB) *FeedbackService {
	return &FeedbackService{db: db}
}

// Save 将反馈写入 feedback 表。
func (s *FeedbackService) Save(ctx context.Context, fb *model.Feedback) error {
	if err := s.db.WithContext(ctx).Create(fb).Error; err != nil {
		return fmt.Errorf("写入反馈: %w", err)
	}
	return nil
}
