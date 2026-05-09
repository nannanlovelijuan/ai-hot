package ai_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/yourusername/ai-hot/backend/internal/ai"
	pkgai "github.com/yourusername/ai-hot/backend/packages/ai"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// mockProvider 实现 pkgai.Provider 接口，用于测试。
type mockProvider struct {
	chatFn     func(ctx context.Context, msgs []pkgai.Message) (string, error)
	chatJSONFn func(ctx context.Context, msgs []pkgai.Message, schema string) (string, error)
}

func (m *mockProvider) Chat(ctx context.Context, msgs []pkgai.Message) (string, error) {
	return m.chatFn(ctx, msgs)
}

func (m *mockProvider) ChatJSON(ctx context.Context, msgs []pkgai.Message, schema string) (string, error) {
	return m.chatJSONFn(ctx, msgs, schema)
}

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	// SQLite 不支持 ENUM，用 TEXT 替代。
	err = db.Exec(`CREATE TABLE items (
		id TEXT PRIMARY KEY,
		title TEXT NOT NULL,
		title_en TEXT,
		url TEXT NOT NULL UNIQUE,
		source_id TEXT NOT NULL,
		source_name TEXT,
		source_handle TEXT,
		source_avatar TEXT,
		published_at DATETIME NOT NULL,
		discovered_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		raw_content TEXT,
		summary TEXT,
		category TEXT,
		score INTEGER,
		is_selected INTEGER NOT NULL DEFAULT 0,
		reason TEXT,
		tags JSON,
		media_urls JSON,
		status TEXT NOT NULL DEFAULT 'PENDING',
		processed_at DATETIME,
		error_msg TEXT
	)`).Error
	require.NoError(t, err)
	return db
}

func insertTestItem(t *testing.T, db *gorm.DB) string {
	t.Helper()
	id := uuid.New().String()
	err := db.Exec(`INSERT INTO items (id, title, url, source_id, published_at, raw_content, status)
		VALUES (?, ?, ?, ?, ?, ?, 'PENDING')`,
		id, "测试标题", "https://example.com/"+id, uuid.New().String(), time.Now(), "测试文章内容",
	).Error
	require.NoError(t, err)
	return id
}

func TestProcessItem_HighScore_IsSelected(t *testing.T) {
	db := setupTestDB(t)
	itemID := insertTestItem(t, db)
	ctx := context.Background()

	summaryProvider := &mockProvider{
		chatFn: func(_ context.Context, _ []pkgai.Message) (string, error) {
			return "这是一段 100 字左右的中文摘要，描述了文章的核心内容。", nil
		},
	}
	scoringProvider := &mockProvider{
		chatJSONFn: func(_ context.Context, _ []pkgai.Message, _ string) (string, error) {
			return `{"score":85,"category":"ai-models","tags":["GPT","OpenAI"]}`, nil
		},
	}
	reasonProvider := &mockProvider{
		chatFn: func(_ context.Context, _ []pkgai.Message) (string, error) {
			return "该模型代表业界最新突破，对从业者具有重要参考价值。", nil
		},
	}

	err := ai.ProcessItem(ctx, db, summaryProvider, scoringProvider, reasonProvider, itemID)
	require.NoError(t, err)

	var status string
	var isSelected int
	var reason *string
	var processedAt *time.Time
	row := db.Raw("SELECT status, is_selected, reason, processed_at FROM items WHERE id = ?", itemID).Row()
	require.NoError(t, row.Scan(&status, &isSelected, &reason, &processedAt))
	require.Equal(t, "DONE", status)
	require.Equal(t, 1, isSelected)
	require.NotNil(t, reason)
	require.NotNil(t, processedAt)
}

func TestProcessItem_LowScore_NotSelected(t *testing.T) {
	db := setupTestDB(t)
	itemID := insertTestItem(t, db)
	ctx := context.Background()

	summaryProvider := &mockProvider{
		chatFn: func(_ context.Context, _ []pkgai.Message) (string, error) {
			return "摘要内容。", nil
		},
	}
	scoringProvider := &mockProvider{
		chatJSONFn: func(_ context.Context, _ []pkgai.Message, _ string) (string, error) {
			return `{"score":65,"category":"tip","tags":["技巧"]}`, nil
		},
	}
	reasonProvider := &mockProvider{
		chatFn: func(_ context.Context, _ []pkgai.Message) (string, error) {
			t.Error("reason provider should not be called for low score")
			return "", nil
		},
	}

	err := ai.ProcessItem(ctx, db, summaryProvider, scoringProvider, reasonProvider, itemID)
	require.NoError(t, err)

	var status string
	var isSelected int
	var reason *string
	row := db.Raw("SELECT status, is_selected, reason FROM items WHERE id = ?", itemID).Row()
	require.NoError(t, row.Scan(&status, &isSelected, &reason))
	require.Equal(t, "DONE", status)
	require.Equal(t, 0, isSelected)
	require.Nil(t, reason)
}

func TestProcessItem_SummaryFail_ReturnsError(t *testing.T) {
	db := setupTestDB(t)
	itemID := insertTestItem(t, db)
	ctx := context.Background()

	summaryProvider := &mockProvider{
		chatFn: func(_ context.Context, _ []pkgai.Message) (string, error) {
			return "", errors.New("网络超时")
		},
	}
	scoringProvider := &mockProvider{
		chatJSONFn: func(_ context.Context, _ []pkgai.Message, _ string) (string, error) {
			return `{"score":80,"category":"ai-models","tags":[]}`, nil
		},
	}
	reasonProvider := &mockProvider{
		chatFn: func(_ context.Context, _ []pkgai.Message) (string, error) {
			return "", nil
		},
	}

	err := ai.ProcessItem(ctx, db, summaryProvider, scoringProvider, reasonProvider, itemID)
	require.Error(t, err)

	var status string
	row := db.Raw("SELECT status FROM items WHERE id = ?", itemID).Row()
	require.NoError(t, row.Scan(&status))
	require.NotEqual(t, "DONE", status)
}

func TestMarkItemFailed(t *testing.T) {
	db := setupTestDB(t)
	itemID := insertTestItem(t, db)
	ctx := context.Background()

	err := ai.MarkItemFailed(ctx, db, itemID, "AI 处理三次失败")
	require.NoError(t, err)

	var status, errMsg string
	row := db.Raw("SELECT status, error_msg FROM items WHERE id = ?", itemID).Row()
	require.NoError(t, row.Scan(&status, &errMsg))
	require.Equal(t, "FAILED", status)
	require.Contains(t, errMsg, "三次失败")
}
