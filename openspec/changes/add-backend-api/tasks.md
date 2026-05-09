# 实现任务

## 1. 中间件

- [ ] 1.1 创建 `backend/internal/middleware/cors.go`，实现允许所有来源的 CORS 中间件（`Access-Control-Allow-Origin: *`，支持 OPTIONS 预检请求返回 204）
  - 涉及文件：`backend/internal/middleware/cors.go`（新建）
  - 覆盖需求：`items-api: 限流`（中间件栈基础）
  - 验证：`go build ./internal/middleware/...` 零错误；`curl -X OPTIONS http://localhost:8080/api/public/items -H "Origin: http://example.com" -v` 响应含 `Access-Control-Allow-Origin: *`

- [ ] 1.2 创建 `backend/internal/middleware/logger.go`，使用 `zap` 实现结构化日志中间件，记录每次请求的 method、path、status、latency
  - 涉及文件：`backend/internal/middleware/logger.go`（新建）
  - 覆盖需求：`items-api: 限流`（中间件栈基础）
  - 验证：`go build ./internal/middleware/...` 零错误；请求后日志输出包含 method、path、status 字段

- [ ] 1.3 创建 `backend/internal/middleware/ratelimit.go`，实现基于 per-IP 的滑动窗口限流：`/api/*` 路由 100 req/min，`/api/img-proxy` 独立 300 req/min；超出返回 429 + ErrorResponse JSON
  - 涉及文件：`backend/internal/middleware/ratelimit.go`（新建）
  - 覆盖需求：`items-api: 限流`、`image-proxy: 图片代理限流`
  - 验证：并发 101 个请求到 `/api/public/items`，第 101 个响应码为 429；并发 301 个到 `/api/img-proxy`，第 301 个为 429

## 2. Items API

- [ ] 2.1 创建 `backend/internal/service/items.go`，实现 `ListItems` 方法：支持 mode（selected/all）、category、**source_type**（RSS/WEB/X_ACCOUNT）、since、q（FULLTEXT MATCH）、take（最大 100）、cursor（keyset pagination）参数；cursor 为 base64(JSON{"pa":"...","id":"..."})，非法 cursor 回退第一页；精选首页缓存 5 分钟，带参数缓存 2 分钟，含 `q` 不缓存
  - 涉及文件：`backend/internal/service/items.go`（新建）
  - 覆盖需求：`items-api: 游标分页`、`items-api: 分类筛选`、`items-api: 信源类型筛选`、`items-api: 全文搜索`、`items-api: Redis 缓存`
  - 验证：集成测试（testcontainers MySQL + Redis）验证：100 条数据取 40 条后 next_cursor 非 null；用 next_cursor 翻页得到 41-80 条；`?source_type=X_ACCOUNT` 仅返回 X_ACCOUNT 来源条目；`?source_type=RSS&category=ai-models` 组合筛选正确；`?q=GPT` 返回含 GPT 的条目；相同请求第二次从 Redis 返回

- [ ] 2.2 创建 `backend/internal/handler/items.go`，实现 `GET /api/public/items` Gin handler：解析查询参数、调用 service、返回 `ItemsResponse` JSON（含 items 数组和 next_cursor）
  - 涉及文件：`backend/internal/handler/items.go`（新建）
  - 覆盖需求：`items-api: 游标分页`、`items-api: 非法游标回退首页`
  - 验证：`curl "http://localhost:8080/api/public/items?take=5"` 返回符合 OpenAPI ItemsResponse schema 的 JSON，状态码 200

## 3. Daily API

- [ ] 3.1 创建 `backend/internal/service/daily.go`，实现三个方法：`GetLatest`（取 date 最大的一条）、`GetByDate`（按 date 查找，未找到返回 ErrNotFound）、`List(take int)`（按 date 降序，不含 content 字段）；结果 Redis 缓存 1 小时
  - 涉及文件：`backend/internal/service/daily.go`（新建）
  - 覆盖需求：`daily-api: 最新日报端点`、`daily-api: 指定日期日报端点`、`daily-api: 日报列表端点`、`daily-api: Redis 缓存`
  - 验证：集成测试验证：daily 表空时 GetLatest 返回 ErrNotFound；GetByDate 不存在日期返回 ErrNotFound；List 按 date 降序返回，不含 content 字段

- [ ] 3.2 创建 `backend/internal/handler/daily.go`，实现三个 Gin handler：`GetLatestDaily`（404 处理）、`GetDailyByDate`（:date 格式校验，非 YYYY-MM-DD 返回 400）、`ListDailies`（take 参数，默认 30）
  - 涉及文件：`backend/internal/handler/daily.go`（新建）
  - 覆盖需求：`daily-api: 最新日报端点`、`daily-api: 指定日期日报端点`、`daily-api: 日报列表端点`
  - 验证：`curl http://localhost:8080/api/public/daily` 在 daily 表为空时返回 404 + ErrorResponse；`curl http://localhost:8080/api/public/daily/2026/05/08` 返回 400

## 4. 图片代理

- [ ] 4.1 创建 `backend/internal/handler/proxy.go`，实现 `GET /api/img-proxy?u=<encoded-url>` handler：校验域名白名单（从环境变量 `IMG_PROXY_WHITELIST` 读取，默认包含 pbs.twimg.com 等）；白名单内则检查本地文件缓存（7 天）；缓存未命中时下载原图、go-webp 压缩（quality=80）、写本地缓存文件、返回；响应头设置 `Cache-Control: public, max-age=604800` 和 `Content-Type: image/webp`
  - 涉及文件：`backend/internal/handler/proxy.go`（新建）
  - 覆盖需求：`image-proxy: 域名白名单校验`、`image-proxy: WebP 压缩`、`image-proxy: 本地文件缓存`、`image-proxy: HTTP 缓存响应头`
  - 验证：非白名单域名返回 403；白名单域名返回 200 + `Content-Type: image/webp`；第二次请求相同 URL 不发出外部 HTTP 请求（观察网络日志）

## 5. RSS Feed

- [ ] 5.1 创建 `backend/internal/handler/feed.go`，使用 `gorilla/feeds` 实现三个 RSS 端点：`/feed`（精选最新 50 条）、`/feed/all`（全部最新 50 条）、`/feed/daily`（日报最新 30 期，description 为 sections HTML 摘要）；并注册 `/rss`、`/feed.xml`、`/rss.xml` 到 `/feed` 的 301 重定向
  - 涉及文件：`backend/internal/handler/feed.go`（新建）
  - 覆盖需求：`rss-feed: 精选 RSS Feed`、`rss-feed: 全部条目 RSS Feed`、`rss-feed: 日报 RSS Feed`、`rss-feed: RSS URL 别名`
  - 验证：`curl http://localhost:8080/feed` 响应 Content-Type 含 `application/rss+xml`，`<item>` 数量 <= 50；`curl -L http://localhost:8080/rss` 返回 200（跟随重定向）

## 6. 路由注册

- [ ] 6.1 修改 `backend/cmd/api/main.go`，注册全部路由：挂载 CORS、logger、ratelimit 中间件；注册所有 public API、img-proxy、RSS、feedback 端点；添加 `GET /api/health` 返回 `{"status":"ok"}`
  - 涉及文件：`backend/cmd/api/main.go`（修改）
  - 覆盖需求：所有 handler specs（路由入口）
  - 验证：`go build ./cmd/api/...` 零错误；`curl http://localhost:8080/api/health` 返回 `{"status":"ok"}`

## 7. 测试

- [ ] 7.1 创建 `backend/internal/handler/items_test.go`，使用 `httptest.NewRecorder` + mock service 验证：正常响应结构（含 next_cursor）、非法 cursor 返回 200 首页、带 category 参数筛选正确传递给 service
  - 涉及文件：`backend/internal/handler/items_test.go`（新建）
  - 覆盖需求：`items-api: 游标分页`、`items-api: 非法游标回退首页`
  - 验证：`go test ./internal/handler/...` 通过

- [ ] 7.2 创建 `backend/internal/handler/proxy_test.go`，验证：非白名单 URL 返回 403、Cache-Control 响应头正确设置
  - 涉及文件：`backend/internal/handler/proxy_test.go`（新建）
  - 覆盖需求：`image-proxy: 域名白名单校验`、`image-proxy: HTTP 缓存响应头`
  - 验证：`go test ./internal/handler/... -run TestProxy` 通过

## 8. 最终验证

- [ ] 8.1 启动完整 API server 执行端到端验证
  - 涉及文件：无需修改
  - 覆盖需求：所有 specs 成功标准
  - 验证：`make dev-infra && go run ./cmd/api/main.go`；依次测试：items 分页、daily 404、img-proxy 403、/feed RSS 格式、限流（并发 101 请求）
