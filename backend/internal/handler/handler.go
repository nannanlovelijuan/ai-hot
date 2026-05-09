package handler

import (
	"context"

	"github.com/yourusername/ai-hot/backend/internal/model"
	"github.com/yourusername/ai-hot/backend/internal/service"
	"go.uber.org/zap"
)

// ItemsLister 是 items service 的查询接口，便于测试替换。
type ItemsLister interface {
	ListItems(ctx context.Context, p service.ListItemsParams) (*service.ItemsResult, error)
}

// DailyQuerier 是 daily service 的查询接口，便于测试替换。
type DailyQuerier interface {
	GetLatest(ctx context.Context) (*model.Daily, error)
	GetByDate(ctx context.Context, date string) (*model.Daily, error)
	List(ctx context.Context, take int) ([]model.Daily, error)
}

// FeedLister 是 feed service 的查询接口，便于测试替换。
type FeedLister interface {
	ListFeedItems(ctx context.Context, selectedOnly bool, limit int) ([]model.Item, error)
}

// FeedbackSaver 是 feedback service 的写入接口，便于测试替换。
type FeedbackSaver interface {
	Save(ctx context.Context, fb *model.Feedback) error
}

// errorField 是 zap 记录 error 的统一辅助函数。
func errorField(err error) zap.Field {
	return zap.Error(err)
}

// Handler 聚合所有 HTTP handler 的依赖。
type Handler struct {
	logger   *zap.Logger
	items    ItemsLister
	daily    DailyQuerier
	feed     FeedLister
	feedback FeedbackSaver
}

// NewHandler 构造 Handler，所有依赖显式注入。
func NewHandler(
	logger *zap.Logger,
	items *service.ItemsService,
	daily *service.DailyService,
	feed *service.FeedService,
	feedback *service.FeedbackService,
) *Handler {
	return &Handler{
		logger:   logger,
		items:    items,
		daily:    daily,
		feed:     feed,
		feedback: feedback,
	}
}
