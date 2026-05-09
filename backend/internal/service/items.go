package service

import (
	"context"
	"crypto/md5"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/yourusername/ai-hot/backend/internal/model"
	"gorm.io/gorm"
)

// ItemsService 封装 items 查询与缓存逻辑。
type ItemsService struct {
	db    *gorm.DB
	redis *redis.Client
}

// NewItemsService 构造 ItemsService。
func NewItemsService(db *gorm.DB, rdb *redis.Client) *ItemsService {
	return &ItemsService{db: db, redis: rdb}
}

// ListItemsParams 是 ListItems 的查询参数。
type ListItemsParams struct {
	Mode       string     // "selected" | "all"
	Category   string
	SourceType string     // "RSS" | "WEB" | "X_ACCOUNT"
	Since      *time.Time
	Q          string
	Take       int        // 最大 100，默认 40
	Cursor     string     // base64(JSON{"pa":"<RFC3339>","id":"<uuid>"})
}

// ItemsResult 是 ListItems 的返回结果。
type ItemsResult struct {
	Items      []model.Item
	NextCursor *string
}

// cursorPayload 是游标的内部表示。
type cursorPayload struct {
	PA string `json:"pa"` // published_at RFC3339
	ID string `json:"id"` // uuid
}

// decodeCursor 解析 base64 游标，失败时返回 nil（回退首页）。
func decodeCursor(cursor string) *cursorPayload {
	if cursor == "" {
		return nil
	}
	raw, err := base64.StdEncoding.DecodeString(cursor)
	if err != nil {
		return nil
	}
	var p cursorPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil
	}
	if p.PA == "" || p.ID == "" {
		return nil
	}
	return &p
}

// encodeCursor 将最后一条记录编码为游标字符串。
func encodeCursor(item model.Item) string {
	p := cursorPayload{PA: item.PublishedAt.UTC().Format(time.RFC3339Nano), ID: item.ID}
	raw, _ := json.Marshal(p)
	return base64.StdEncoding.EncodeToString(raw)
}

// cacheKey 根据参数生成 Redis 缓存 key。
func cacheKey(p ListItemsParams) string {
	b, _ := json.Marshal(p)
	return fmt.Sprintf("items:%x", md5.Sum(b))
}

// cacheTTL 根据参数决定缓存有效期；含 q 参数时返回 0（不缓存）。
func cacheTTL(p ListItemsParams) time.Duration {
	if p.Q != "" {
		return 0
	}
	if p.Category != "" || p.SourceType != "" || p.Since != nil {
		return 2 * time.Minute
	}
	if p.Mode == "selected" || p.Mode == "" {
		return 5 * time.Minute
	}
	return 2 * time.Minute
}

// ListItems 执行游标分页查询，支持过滤和全文搜索。
func (s *ItemsService) ListItems(ctx context.Context, p ListItemsParams) (*ItemsResult, error) {
	take := p.Take
	if take <= 0 {
		take = 40
	}
	if take > 100 {
		take = 100
	}
	p.Take = take

	ttl := cacheTTL(p)
	if ttl > 0 {
		key := cacheKey(p)
		if cached, err := s.redis.Get(ctx, key).Bytes(); err == nil {
			var result ItemsResult
			if json.Unmarshal(cached, &result) == nil {
				return &result, nil
			}
		} else if !errors.Is(err, redis.Nil) {
			// Redis 不可用时降级到 DB，不返回错误
		}
	}

	query := s.db.WithContext(ctx).Model(&model.Item{})

	// mode 过滤
	if p.Mode == "" || p.Mode == "selected" {
		query = query.Where("is_selected = ?", true)
	}

	// 可选过滤条件
	if p.Category != "" {
		query = query.Where("LOWER(category) = ?", strings.ToLower(p.Category))
	}
	if p.SourceType != "" {
		// source_type 存储在 sources 表，items 通过 source_id 关联；
		// 当前 items 表无 source_type 字段，按 source_id 子查询过滤
		subQuery := s.db.Table("sources").Select("id").Where("type = ?", p.SourceType)
		query = query.Where("source_id IN (?)", subQuery)
	}
	if p.Since != nil {
		query = query.Where("published_at >= ?", p.Since)
	}
	if p.Q != "" {
		query = query.Where("MATCH(title, summary) AGAINST(? IN BOOLEAN MODE)", p.Q)
	}

	// 游标翻页
	cur := decodeCursor(p.Cursor)
	if cur != nil {
		pa, err := time.Parse(time.RFC3339Nano, cur.PA)
		if err == nil {
			query = query.Where("(published_at < ? OR (published_at = ? AND id < ?))", pa, pa, cur.ID)
		}
		// 解析失败则回退首页，已通过 cur == nil 判断覆盖
	}

	query = query.Order("published_at DESC, id DESC").Limit(take)

	var items []model.Item
	if err := query.Find(&items).Error; err != nil {
		return nil, fmt.Errorf("查询 items: %w", err)
	}

	result := &ItemsResult{Items: items}
	if len(items) == take {
		nc := encodeCursor(items[len(items)-1])
		result.NextCursor = &nc
	}

	// 写入缓存
	if ttl > 0 {
		if b, err := json.Marshal(result); err == nil {
			key := cacheKey(p)
			_ = s.redis.Set(ctx, key, b, ttl).Err()
		}
	}

	return result, nil
}
