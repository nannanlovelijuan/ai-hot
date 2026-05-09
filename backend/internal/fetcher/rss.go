package fetcher

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/mmcdole/gofeed"
)

// RSSFetcher 通过 gofeed 解析 RSS 2.0 和 Atom 格式的 Feed。
type RSSFetcher struct {
	client *http.Client
}

// NewRSSFetcher 创建一个带 10 秒超时的 RSSFetcher。
func NewRSSFetcher() *RSSFetcher {
	return &RSSFetcher{
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

// Fetch 抓取并解析 source.Config["url"] 指定的 RSS/Atom Feed。
// 发布时间优先取 PublishedParsed，回退 UpdatedParsed，均为 nil 时用 time.Now()。
func (f *RSSFetcher) Fetch(ctx context.Context, source Source) ([]RawItem, error) {
	fp := gofeed.NewParser()
	fp.Client = f.client

	feed, err := fp.ParseURLWithContext(source.Config["url"], ctx)
	if err != nil {
		return nil, fmt.Errorf("rss fetch %s: %w", source.Config["url"], err)
	}

	items := make([]RawItem, 0, len(feed.Items))
	for _, it := range feed.Items {
		pub := time.Now()
		if it.PublishedParsed != nil {
			pub = *it.PublishedParsed
		} else if it.UpdatedParsed != nil {
			pub = *it.UpdatedParsed
		}
		items = append(items, RawItem{
			Title:        it.Title,
			URL:          it.Link,
			PublishedAt:  pub,
			RawContent:   it.Content,
			SourceID:     source.ID,
			SourceName:   source.Name,
			SourceAvatar: source.Avatar,
		})
	}
	return items, nil
}
