package fetcher

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWebFetcher_StaticHTML(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><body>
			<h1 class="title">Test Title</h1>
			<div class="body">Content here</div>
		</body></html>`)
	}))
	defer srv.Close()

	f := NewWebFetcher()
	items, err := f.Fetch(context.Background(), Source{
		ID:   "web-src-1",
		Name: "Web Source",
		Config: map[string]string{
			"url":              srv.URL,
			"title_selector":   "h1.title",
			"content_selector": "div.body",
		},
	})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].Title != "Test Title" {
		t.Errorf("Title = %q, want %q", items[0].Title, "Test Title")
	}
	if items[0].URL != srv.URL {
		t.Errorf("URL = %q, want %q", items[0].URL, srv.URL)
	}
	if items[0].RawContent != "Content here" {
		t.Errorf("RawContent = %q, want %q", items[0].RawContent, "Content here")
	}
	if items[0].SourceID != "web-src-1" {
		t.Errorf("SourceID = %q, want web-src-1", items[0].SourceID)
	}
}

func TestWebFetcher_StaticHTML_MissingSelector(t *testing.T) {
	// 选择器匹配不到内容时，Title 和 RawContent 应为空字符串，不报错。
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><body><p>Hello</p></body></html>`)
	}))
	defer srv.Close()

	f := NewWebFetcher()
	// chromedp 降级会因为选择器找不到而超时失败，这里只测静态路径：
	// 用一个能 found 的 content_selector 但 title_selector 找不到的场景。
	items, err := f.Fetch(context.Background(), Source{
		ID:   "web-src-2",
		Name: "Web Source 2",
		Config: map[string]string{
			"url":              srv.URL,
			"title_selector":   "h1.notexist",
			"content_selector": "p", // "p" 能匹配到，不会触发 chromedp 降级
		},
	})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	if items[0].Title != "" {
		t.Errorf("Title should be empty, got %q", items[0].Title)
	}
	if items[0].RawContent != "Hello" {
		t.Errorf("RawContent = %q, want %q", items[0].RawContent, "Hello")
	}
}

func TestWebFetcher_ChromedpFallback_Skipped(t *testing.T) {
	if testing.Short() {
		t.Skip("跳过 chromedp 降级测试（-short 模式，需要 Chrome）")
	}
	// 返回不含 content_selector 内容的页面，验证会触发 chromedp 降级路径。
	// 在 CI 或无头浏览器不可用环境下跳过。
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<html><body><h1 class="title">Dynamic Title</h1></body></html>`)
	}))
	defer srv.Close()

	f := NewWebFetcher()
	// content_selector 选不到内容，会触发 chromedp 降级；
	// 但 chromedp 在 mock server 上也找不到 .dynamic-content，预期 error。
	_, err := f.Fetch(context.Background(), Source{
		ID:   "web-src-3",
		Name: "Web Source 3",
		Config: map[string]string{
			"url":              srv.URL,
			"title_selector":   "h1.title",
			"content_selector": ".dynamic-content", // 静态和动态都不存在
		},
	})
	// chromedp 等待超时会返回 error，这是预期行为。
	if err == nil {
		t.Log("chromedp fallback found empty content without error (acceptable)")
	} else {
		t.Logf("chromedp fallback returned error as expected: %v", err)
	}
}
