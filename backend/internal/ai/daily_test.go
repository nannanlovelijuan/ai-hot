package ai_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/yourusername/ai-hot/backend/internal/ai"
	pkgai "github.com/yourusername/ai-hot/backend/packages/ai"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupDailyDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.Exec(`CREATE TABLE items (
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
	)`).Error)
	require.NoError(t, db.Exec(`CREATE TABLE daily (
		id TEXT PRIMARY KEY,
		date TEXT NOT NULL UNIQUE,
		generated_at DATETIME NOT NULL,
		window_start DATETIME NOT NULL,
		window_end DATETIME NOT NULL,
		content JSON NOT NULL
	)`).Error)
	return db
}

func insertDoneItem(t *testing.T, db *gorm.DB, category string, publishedAt time.Time) {
	t.Helper()
	id := uuid.New().String()
	score := 80
	err := db.Exec(`INSERT INTO items (id, title, url, source_id, source_name, published_at, summary, category, score, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'DONE')`,
		id, "测试标题 - "+category, "https://example.com/"+id, uuid.New().String(),
		"测试来源", publishedAt, "测试摘要", category, score,
	).Error
	require.NoError(t, err)
}

func noopProvider() pkgai.Provider {
	return &mockProvider{
		chatFn: func(_ context.Context, _ []pkgai.Message) (string, error) {
			return "section 摘要", nil
		},
		chatJSONFn: func(_ context.Context, _ []pkgai.Message, _ string) (string, error) {
			return `{"score":80,"category":"ai-models","tags":[]}`, nil
		},
	}
}

func TestGenerateDaily_FiveCategories(t *testing.T) {
	db := setupDailyDB(t)
	ctx := context.Background()

	yesterday := time.Now().AddDate(0, 0, -1)
	date := yesterday.Format("2006-01-02")

	cats := []string{"ai-models", "ai-products", "industry", "paper", "tip"}
	for _, cat := range cats {
		for i := 0; i < 3; i++ {
			insertDoneItem(t, db, cat, yesterday)
		}
	}

	daily, err := ai.GenerateDaily(ctx, db, noopProvider(), nil, date)
	require.NoError(t, err)
	require.NotNil(t, daily)
	require.Equal(t, date, daily.Date)

	var count int64
	db.Raw("SELECT COUNT(*) FROM daily WHERE date = ?", date).Scan(&count)
	require.Equal(t, int64(1), count)
}

func TestGenerateDaily_TwoCategories(t *testing.T) {
	db := setupDailyDB(t)
	ctx := context.Background()

	yesterday := time.Now().AddDate(0, 0, -1)
	date := yesterday.Format("2006-01-02")

	insertDoneItem(t, db, "ai-models", yesterday)
	insertDoneItem(t, db, "paper", yesterday)

	daily, err := ai.GenerateDaily(ctx, db, noopProvider(), nil, date)
	require.NoError(t, err)
	require.NotNil(t, daily)
	require.Equal(t, date, daily.Date)
}

func TestGenerateDaily_NoItems_ReturnsNil(t *testing.T) {
	db := setupDailyDB(t)
	ctx := context.Background()

	date := time.Now().AddDate(0, 0, -1).Format("2006-01-02")

	daily, err := ai.GenerateDaily(ctx, db, noopProvider(), nil, date)
	require.NoError(t, err)
	require.Nil(t, daily)

	var count int64
	db.Raw("SELECT COUNT(*) FROM daily WHERE date = ?", date).Scan(&count)
	require.Equal(t, int64(0), count)
}

func TestGenerateDaily_DuplicateDate_InsertIgnore(t *testing.T) {
	db := setupDailyDB(t)
	ctx := context.Background()

	yesterday := time.Now().AddDate(0, 0, -1)
	date := yesterday.Format("2006-01-02")
	insertDoneItem(t, db, "ai-models", yesterday)

	// 第一次生成
	daily1, err := ai.GenerateDaily(ctx, db, noopProvider(), nil, date)
	require.NoError(t, err)
	require.NotNil(t, daily1)

	// 第二次生成，INSERT IGNORE，不报错，表中仍只有 1 条
	_, err = ai.GenerateDaily(ctx, db, noopProvider(), nil, date)
	require.NoError(t, err)

	var count int64
	db.Raw("SELECT COUNT(*) FROM daily WHERE date = ?", date).Scan(&count)
	require.Equal(t, int64(1), count)
}
