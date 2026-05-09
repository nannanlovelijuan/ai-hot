package fetcher

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/chromedp/chromedp"
)

// WebFetcher 通过 goquery 静态解析 HTML，内容为空时降级使用 chromedp 渲染。
type WebFetcher struct {
	client *http.Client
}

// NewWebFetcher 创建一个带 15 秒超时的 WebFetcher。
func NewWebFetcher() *WebFetcher {
	return &WebFetcher{client: &http.Client{Timeout: 15 * time.Second}}
}

// Fetch 从 source.Config["url"] 抓取页面，通过 CSS 选择器提取 title 和 content。
// 静态抓取 content 为空时自动降级使用 chromedp 进行动态渲染。
func (f *WebFetcher) Fetch(ctx context.Context, source Source) ([]RawItem, error) {
	url := source.Config["url"]
	titleSel := source.Config["title_selector"]
	contentSel := source.Config["content_selector"]

	title, content, err := f.fetchStatic(ctx, url, titleSel, contentSel)
	if err != nil {
		return nil, fmt.Errorf("web fetch static %s: %w", url, err)
	}

	// 静态抓取 content 为空时降级到 chromedp 动态渲染。
	if content == "" {
		content, err = f.fetchWithChromedp(ctx, url, contentSel)
		if err != nil {
			return nil, fmt.Errorf("web fetch chromedp %s: %w", url, err)
		}
	}

	return []RawItem{{
		Title:        title,
		URL:          url,
		PublishedAt:  time.Now(),
		RawContent:   content,
		SourceID:     source.ID,
		SourceName:   source.Name,
		SourceAvatar: source.Avatar,
	}}, nil
}

// fetchStatic 使用 goquery 提取静态 HTML 中指定选择器的文本内容。
func (f *WebFetcher) fetchStatic(ctx context.Context, url, titleSel, contentSel string) (string, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", "", err
	}
	resp, err := f.client.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return "", "", err
	}

	title := strings.TrimSpace(doc.Find(titleSel).First().Text())
	content := strings.TrimSpace(doc.Find(contentSel).First().Text())
	return title, content, nil
}

// fetchWithChromedp 使用 chromedp 渲染页面并等待选择器出现后提取文本，超时 30 秒。
func (f *WebFetcher) fetchWithChromedp(ctx context.Context, url, selector string) (string, error) {
	timeoutCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	allocCtx, cancelAlloc := chromedp.NewExecAllocator(timeoutCtx, chromedp.DefaultExecAllocatorOptions[:]...)
	defer cancelAlloc()

	chromectx, cancelChrome := chromedp.NewContext(allocCtx)
	defer cancelChrome()

	var result string
	err := chromedp.Run(chromectx,
		chromedp.Navigate(url),
		chromedp.WaitVisible(selector, chromedp.ByQuery),
		chromedp.Text(selector, &result, chromedp.ByQuery),
	)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(result), nil
}
