package fetcher

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// rss2Feed 生成包含 n 条 item 的 RSS 2.0 XML。
func rss2Feed(n int) string {
	items := ""
	for i := 1; i <= n; i++ {
		items += fmt.Sprintf(`
		<item>
			<title>Title %d</title>
			<link>https://example.com/item/%d</link>
			<pubDate>Mon, 01 Jan 2024 00:00:00 +0000</pubDate>
			<description>Content %d</description>
		</item>`, i, i, i)
	}
	return `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
<channel>
	<title>Test Feed</title>
	<link>https://example.com</link>` + items + `
</channel>
</rss>`
}

// atomFeed 生成包含 n 条 entry 的 Atom XML。
func atomFeed(n int) string {
	entries := ""
	for i := 1; i <= n; i++ {
		entries += fmt.Sprintf(`
	<entry>
		<title>Atom Entry %d</title>
		<link href="https://example.com/atom/%d"/>
		<updated>2024-01-0%dT00:00:00Z</updated>
		<content>Atom Content %d</content>
	</entry>`, i, i, i, i)
	}
	return `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
	<title>Atom Feed</title>
	<link href="https://example.com"/>` + entries + `
</feed>`
}

// rss2FeedNoPubDate 生成不含 pubDate 但有 updated 的 RSS（用 Atom 格式模拟回退）。
func atomFeedWithUpdatedOnly() string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
	<title>No PubDate Feed</title>
	<link href="https://example.com"/>
	<entry>
		<title>Entry No Published</title>
		<link href="https://example.com/no-pub"/>
		<updated>2024-06-15T12:00:00Z</updated>
	</entry>
</feed>`
}

// rss2FeedNoDate 生成完全没有日期的 RSS 2.0。
func rss2FeedNoDate() string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
<channel>
	<title>No Date Feed</title>
	<link>https://example.com</link>
	<item>
		<title>Item Without Date</title>
		<link>https://example.com/no-date</link>
	</item>
</channel>
</rss>`
}

func TestRSSFetcher_RSS2(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		fmt.Fprint(w, rss2Feed(5))
	}))
	defer srv.Close()

	f := NewRSSFetcher()
	items, err := f.Fetch(context.Background(), Source{
		ID:   "src-1",
		Name: "Test Source",
		Config: map[string]string{
			"url": srv.URL,
		},
	})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(items) != 5 {
		t.Fatalf("expected 5 items, got %d", len(items))
	}
	for i, item := range items {
		expected := fmt.Sprintf("Title %d", i+1)
		if item.Title != expected {
			t.Errorf("item[%d].Title = %q, want %q", i, item.Title, expected)
		}
		expectedURL := fmt.Sprintf("https://example.com/item/%d", i+1)
		if item.URL != expectedURL {
			t.Errorf("item[%d].URL = %q, want %q", i, item.URL, expectedURL)
		}
		if item.SourceID != "src-1" {
			t.Errorf("item[%d].SourceID = %q, want src-1", i, item.SourceID)
		}
	}
}

func TestRSSFetcher_Atom(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/atom+xml")
		fmt.Fprint(w, atomFeed(3))
	}))
	defer srv.Close()

	f := NewRSSFetcher()
	items, err := f.Fetch(context.Background(), Source{
		ID:   "src-atom",
		Name: "Atom Source",
		Config: map[string]string{
			"url": srv.URL,
		},
	})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("expected 3 items, got %d", len(items))
	}
	for i, item := range items {
		expected := fmt.Sprintf("Atom Entry %d", i+1)
		if item.Title != expected {
			t.Errorf("item[%d].Title = %q, want %q", i, item.Title, expected)
		}
	}
}

func TestRSSFetcher_FallbackToUpdated(t *testing.T) {
	// Atom entry 只有 updated 而没有 published，验证 PublishedAt 回退到 updated。
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/atom+xml")
		fmt.Fprint(w, atomFeedWithUpdatedOnly())
	}))
	defer srv.Close()

	f := NewRSSFetcher()
	items, err := f.Fetch(context.Background(), Source{
		ID:   "src-fallback",
		Name: "Fallback Source",
		Config: map[string]string{
			"url": srv.URL,
		},
	})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	expected, _ := time.Parse(time.RFC3339, "2024-06-15T12:00:00Z")
	if !items[0].PublishedAt.Equal(expected) {
		t.Errorf("PublishedAt = %v, want %v", items[0].PublishedAt, expected)
	}
}

func TestRSSFetcher_NoDateFallbackToNow(t *testing.T) {
	// RSS item 完全没有日期，验证 PublishedAt 不为零值（回退到 time.Now()）。
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		fmt.Fprint(w, rss2FeedNoDate())
	}))
	defer srv.Close()

	before := time.Now().Add(-time.Second)
	f := NewRSSFetcher()
	items, err := f.Fetch(context.Background(), Source{
		ID:   "src-nodate",
		Name: "NoDate Source",
		Config: map[string]string{
			"url": srv.URL,
		},
	})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].PublishedAt.IsZero() {
		t.Error("PublishedAt should not be zero")
	}
	if items[0].PublishedAt.Before(before) {
		t.Errorf("PublishedAt %v is before test start %v, should use time.Now()", items[0].PublishedAt, before)
	}
}

func TestRSSFetcher_Timeout(t *testing.T) {
	if testing.Short() {
		t.Skip("跳过超时测试（-short 模式）")
	}
	// mock handler 阻塞 15 秒，fetcher 设置 10 秒超时，验证返回 error。
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(15 * time.Second)
		fmt.Fprint(w, rss2Feed(1))
	}))
	defer srv.Close()

	f := NewRSSFetcher()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := f.Fetch(ctx, Source{
		ID:   "src-timeout",
		Name: "Timeout Source",
		Config: map[string]string{
			"url": srv.URL,
		},
	})
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
}
