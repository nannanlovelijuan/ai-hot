# RSS 抓取器 规格变更

## ADDED Requirements

### Requirement: RSS/Atom 统一解析

系统 SHALL 使用 `gofeed` 解析 RSS 2.0 和 Atom 格式的 Feed，自动识别格式，无需手动指定。

#### Scenario: RSS 2.0 解析

- GIVEN mock HTTP server 提供标准 RSS 2.0 XML（含 5 条 item）
- WHEN 调用 `RSSFetcher.Fetch(ctx, source)`
- THEN 返回 5 个 `RawItem`，每个包含 title、url、published_at

#### Scenario: Atom 格式解析

- GIVEN mock HTTP server 提供标准 Atom XML（含 3 条 entry）
- WHEN 调用 `RSSFetcher.Fetch(ctx, source)`
- THEN 返回 3 个 `RawItem`

### Requirement: 发布时间回退策略

系统 SHALL 优先使用 `item.PublishedParsed`，若为 nil 则回退到 `item.UpdatedParsed`，若均为 nil 则使用当前时间。

#### Scenario: 无 pubDate 时回退 updated

- GIVEN RSS item 无 `<pubDate>` 但有 `<updated>` 字段
- WHEN 解析该 item
- THEN `RawItem.published_at` 等于 `<updated>` 解析结果

### Requirement: 抓取超时控制

系统 SHALL 对每次 HTTP 请求设置 10 秒超时。

#### Scenario: 抓取超时

- GIVEN mock HTTP server 阻塞 15 秒
- WHEN 调用 `RSSFetcher.Fetch(ctx, source)`
- THEN 10 秒内返回 error，错误类型为超时

### Requirement: 单 source 失败不影响其他

系统 SHALL 在批量抓取时，单个 source 失败仅记录 `sources.last_error`，不终止其他 source 的抓取。

#### Scenario: 一个 source 失败

- GIVEN 3 个 source，第 2 个 source URL 返回 500
- WHEN 执行批量 fetch:rss 任务
- THEN source 1 和 source 3 的数据正常写入 items 表；source 2 的 last_error 有内容
