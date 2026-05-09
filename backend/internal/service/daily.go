package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/yourusername/ai-hot/backend/internal/model"
	"gorm.io/gorm"
)

// ErrNotFound 表示数据库中没有符合条件的记录。
var ErrNotFound = errors.New("not found")

const dailyCacheTTL = time.Hour

// DailyService 封装 daily 查询与缓存逻辑。
type DailyService struct {
	db    *gorm.DB
	redis *redis.Client
}

// NewDailyService 构造 DailyService。
func NewDailyService(db *gorm.DB, rdb *redis.Client) *DailyService {
	return &DailyService{db: db, redis: rdb}
}

// GetLatest 返回 date 最大的一条日报记录。
func (s *DailyService) GetLatest(ctx context.Context) (*model.Daily, error) {
	const key = "daily:latest"
	if cached, err := s.redis.Get(ctx, key).Bytes(); err == nil {
		var d model.Daily
		if json.Unmarshal(cached, &d) == nil {
			return &d, nil
		}
	}

	var d model.Daily
	if err := s.db.WithContext(ctx).Order("date DESC").First(&d).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("查询最新日报: %w", err)
	}

	if b, err := json.Marshal(d); err == nil {
		_ = s.redis.Set(ctx, key, b, dailyCacheTTL).Err()
	}
	return &d, nil
}

// GetByDate 按 date 字符串（YYYY-MM-DD）查找日报；未找到时返回 ErrNotFound。
func (s *DailyService) GetByDate(ctx context.Context, date string) (*model.Daily, error) {
	key := "daily:date:" + date
	if cached, err := s.redis.Get(ctx, key).Bytes(); err == nil {
		var d model.Daily
		if json.Unmarshal(cached, &d) == nil {
			return &d, nil
		}
	}

	var d model.Daily
	if err := s.db.WithContext(ctx).Where("date = ?", date).First(&d).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("查询日报 %s: %w", date, err)
	}

	if b, err := json.Marshal(d); err == nil {
		_ = s.redis.Set(ctx, key, b, dailyCacheTTL).Err()
	}
	return &d, nil
}

// dailySummary 是不含 content 字段的日报摘要，用于列表场景。
type dailySummary struct {
	ID          string    `json:"id"`
	Date        string    `json:"date"`
	GeneratedAt time.Time `json:"generated_at"`
	WindowStart time.Time `json:"window_start"`
	WindowEnd   time.Time `json:"window_end"`
}

// List 按 date 降序返回最近 take 条日报摘要（不含 content 字段），结果缓存 1 小时。
func (s *DailyService) List(ctx context.Context, take int) ([]model.Daily, error) {
	key := fmt.Sprintf("daily:list:%d", take)
	if cached, err := s.redis.Get(ctx, key).Bytes(); err == nil {
		var ds []model.Daily
		if json.Unmarshal(cached, &ds) == nil {
			return ds, nil
		}
	}

	var ds []model.Daily
	// 只选取非 content 字段
	if err := s.db.WithContext(ctx).
		Select("id, date, generated_at, window_start, window_end").
		Order("date DESC").
		Limit(take).
		Find(&ds).Error; err != nil {
		return nil, fmt.Errorf("查询日报列表: %w", err)
	}

	if b, err := json.Marshal(ds); err == nil {
		_ = s.redis.Set(ctx, key, b, dailyCacheTTL).Err()
	}
	return ds, nil
}
