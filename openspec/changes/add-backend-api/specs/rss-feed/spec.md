# RSS Feed 输出 规格变更

## ADDED Requirements

### Requirement: 精选 RSS Feed

系统 SHALL 实现 `GET /feed`，输出标准 RSS 2.0 XML，包含最新 50 条 is_selected=true 的条目，按 published_at 降序。

#### Scenario: 精选 Feed 响应

- GIVEN items 表有 60 条 is_selected=true 的记录
- WHEN GET `/feed`
- THEN 响应 Content-Type 为 `application/rss+xml; charset=utf-8`，`<item>` 数量为 50

#### Scenario: Feed 被 RSS Reader 识别

- GIVEN `/feed` 已部署
- WHEN 在 Reeder 或 Inoreader 中添加订阅
- THEN 成功订阅，显示频道名和条目列表

### Requirement: 全部条目 RSS Feed

系统 SHALL 实现 `GET /feed/all`，输出最新 50 条全部条目（不限 is_selected）的 RSS 2.0 XML。

#### Scenario: 全部 Feed 包含未精选条目

- GIVEN items 表有未精选条目
- WHEN GET `/feed/all`
- THEN 响应包含 is_selected=false 的条目

### Requirement: 日报 RSS Feed

系统 SHALL 实现 `GET /feed/daily`，输出最新 30 期日报的 RSS 2.0 XML，每期日报作为一个 `<item>`，description 为 sections 的 HTML 摘要。

#### Scenario: 日报 Feed 格式

- GIVEN daily 表有 35 条记录
- WHEN GET `/feed/daily`
- THEN 响应包含 30 个 `<item>`，每个 `<title>` 为 "AI HOT 日报 {date}"

### Requirement: RSS URL 别名

系统 SHALL 将 `/rss`、`/feed.xml`、`/rss.xml` 重定向到 `/feed`，HTTP 状态码 301。

#### Scenario: 别名重定向

- GIVEN 请求 `/rss`
- WHEN GET `/rss`
- THEN 响应状态码 301，Location 头为 `/feed`
