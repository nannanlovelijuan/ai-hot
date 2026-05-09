# Items API 规格变更

## ADDED Requirements

### Requirement: 游标分页

系统 SHALL 实现 keyset pagination，游标为 base64 编码的 `{"pa":"<published_at>","id":"<uuid>"}` JSON，通过 `?cursor=` 参数传递。

#### Scenario: 首页请求

- GIVEN items 表有 100 条 is_selected=true 的记录
- WHEN GET `/api/public/items?mode=selected&take=40`
- THEN 响应 `items` 数组长度为 40，`next_cursor` 非 null

#### Scenario: 游标翻页

- GIVEN 首页响应返回 next_cursor = "xxx"
- WHEN GET `/api/public/items?cursor=xxx`
- THEN 响应 items 的第一条 published_at <= 上一页最后一条的 published_at

#### Scenario: 非法游标回退首页

- GIVEN cursor = "invalid-base64!!"
- WHEN GET `/api/public/items?cursor=invalid-base64!!`
- THEN 响应 200，items 为第一页数据，next_cursor 正常

#### Scenario: 最后一页

- GIVEN 总条目 <= take 数量
- WHEN 请求最后一页
- THEN `next_cursor` 为 null

### Requirement: 分类筛选

系统 SHALL 支持 `?category=` 参数筛选，值为 ENUM 中的一个，不区分大小写。

#### Scenario: 分类筛选

- GIVEN items 表有 ai-models 和 ai-products 两类记录
- WHEN GET `/api/public/items?category=ai-models`
- THEN 响应 items 全部为 category=ai-models

### Requirement: 信源类型筛选

系统 SHALL 支持 `?source_type=` 参数筛选，值为 ENUM `RSS|WEB|X_ACCOUNT` 之一，不传时不限制。

#### Scenario: 信源类型筛选

- GIVEN items 表有 source 类型为 RSS 和 X_ACCOUNT 的记录
- WHEN GET `/api/public/items?source_type=X_ACCOUNT`
- THEN 响应 items 全部来自 X_ACCOUNT 类型的 source

#### Scenario: 与 category 组合筛选

- GIVEN items 表有多条记录，类型和分类各不同
- WHEN GET `/api/public/items?source_type=RSS&category=ai-models`
- THEN 响应 items 同时满足 source.type=RSS 且 category=ai-models

### Requirement: 全文搜索

系统 SHALL 支持 `?q=` 参数，使用 MySQL FULLTEXT `MATCH(title, summary) AGAINST(? IN BOOLEAN MODE)` 执行搜索，不对搜索结果使用 Redis 缓存。

#### Scenario: 全文搜索

- GIVEN items 表有 title 含 "GPT-5" 的记录
- WHEN GET `/api/public/items?q=GPT-5`
- THEN 响应包含该记录

#### Scenario: 搜索无结果

- GIVEN 搜索词在任何 item 中不存在
- WHEN GET `/api/public/items?q=xyzxyzxyz`
- THEN 响应 `{"items": [], "next_cursor": null}`，状态码 200

### Requirement: Redis 缓存

系统 SHALL 对精选首页（无参数，mode=selected）缓存 5 分钟，带参数请求缓存 2 分钟，含 `?q=` 的搜索请求不缓存。

#### Scenario: 缓存命中

- GIVEN 首次请求已被缓存
- WHEN 相同参数的第二次请求到达
- THEN 响应时间 < 10ms（Redis 直接返回），不查询 MySQL

### Requirement: 限流

系统 SHALL 对 `/api/*` 路由限制每 IP 100 次/分钟，超出返回 429。

#### Scenario: 超过限流

- GIVEN 同一 IP 在 1 分钟内发送 101 个请求
- WHEN 第 101 个请求到达
- THEN 响应状态码为 429，body 为 ErrorResponse 格式
