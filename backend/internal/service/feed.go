package service

import (
	"context"
	"fmt"

	"github.com/yourusername/ai-hot/backend/internal/model"
	"gorm.io/gorm"
)

// FeedService 提供 RSS Feed 所需的 items 查询逻辑。
type FeedService struct {
	db *gorm.DB
}

// NewFeedService 构造 FeedService。
func NewFeedService(db *gorm.DB) *FeedService {
	return &FeedService{db: db}
}

// ListFeedItems 查询最新 limit 条 items；selectedOnly=true 时只返回精选。
func (s *FeedService) ListFeedItems(ctx context.Context, selectedOnly bool, limit int) ([]model.Item, error) {
	query := s.db.WithContext(ctx).Model(&model.Item{})
	if selectedOnly {
		query = query.Where("is_selected = ?", true)
	}
	var items []model.Item
	if err := query.Order("published_at DESC").Limit(limit).Find(&items).Error; err != nil {
		return nil, fmt.Errorf("查询 feed items: %w", err)
	}
	return items, nil
}
