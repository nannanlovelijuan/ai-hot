// Package fetcher 定义数据抓取层的公共类型与接口。
package fetcher

import (
	"context"
	"time"
)

// RawItem 是从各类 Source 抓取到的原始条目，尚未经过 AI 处理。
type RawItem struct {
	Title        string
	URL          string
	PublishedAt  time.Time
	RawContent   string
	SourceID     string
	SourceName   string
	SourceAvatar string
	MediaURLs    []string
}

// Source 是 Fetcher 所需的数据源描述，由调用方从 model.Source 转换而来。
type Source struct {
	ID     string
	Type   string
	Name   string
	Config map[string]string
	Avatar string
}

// Fetcher 是所有数据源抓取器的统一接口。
type Fetcher interface {
	Fetch(ctx context.Context, source Source) ([]RawItem, error)
}
