# 实现任务

## 1. 公共类型定义

- [ ] 1.1 创建 `backend/internal/fetcher/types.go`，定义 `RawItem` 结构体（Title、URL、PublishedAt、RawContent、SourceID、SourceName、SourceAvatar、MediaURLs 字段）和 `Fetcher` 接口（`Fetch(ctx, source) ([]RawItem, error)`）
  - 涉及文件：`backend/internal/fetcher/types.go`（新建）
  - 覆盖需求：`rss-fetcher: RSS/Atom 统一解析`
  - 验证：`cd backend && go build ./internal/fetcher/...` 零错误

## 2. RSS 抓取器

- [ ] 2.1 创建 `backend/internal/fetcher/rss.go`，实现 `RSSFetcher`：使用 `gofeed.NewParser()` 解析 URL，HTTP client 设置 10 秒超时；published_at 优先取 `PublishedParsed`，回退 `UpdatedParsed`，均为 nil 时用 `time.Now()`；实现 `Fetcher` 接口
  - 涉及文件：`backend/internal/fetcher/rss.go`（新建）
  - 覆盖需求：`rss-fetcher: RSS/Atom 统一解析`、`rss-fetcher: 发布时间回退策略`、`rss-fetcher: 抓取超时控制`
  - 验证：单元测试（见 2.2）通过

- [ ] 2.2 创建 `backend/internal/fetcher/rss_test.go`，使用 `httptest.NewServer` 覆盖：RSS 2.0 解析（5 条 item → 5 个 RawItem）、Atom 解析（3 条 entry）、无 pubDate 时回退 updated、超时（mock 阻塞 15s，10s 超时）
  - 涉及文件：`backend/internal/fetcher/rss_test.go`（新建）
  - 覆盖需求：`rss-fetcher: RSS/Atom 统一解析`、`rss-fetcher: 发布时间回退策略`、`rss-fetcher: 抓取超时控制`
  - 验证：`cd backend && go test ./internal/fetcher/... -run TestRSS` 全部通过

## 3. 网页抓取器

- [ ] 3.1 创建 `backend/internal/fetcher/web.go`，实现 `WebFetcher`：静态路径使用 `goquery` 提取 CSS 选择器内容；内容为空时调用 `fetchWithChromedp`（chromedp 等待选择器出现，超时 30 秒）；source.Config 中读取 `url`、`title_selector`、`content_selector` 字段
  - 涉及文件：`backend/internal/fetcher/web.go`（新建）
  - 覆盖需求：`web-scraper: CSS 选择器提取`、`web-scraper: chromedp 降级`、`web-scraper: chromedp 超时限制`
  - 验证：`cd backend && go build ./internal/fetcher/...` 零错误；单元测试通过

- [ ] 3.2 创建 `backend/internal/fetcher/web_test.go`，使用 `httptest.NewServer` 覆盖：静态 HTML goquery 提取、chromedp 超时场景（mock 返回空 selector 内容，验证降级调用）
  - 涉及文件：`backend/internal/fetcher/web_test.go`（新建）
  - 覆盖需求：`web-scraper: CSS 选择器提取`
  - 验证：`go test ./internal/fetcher/... -run TestWeb` 通过（chromedp 测试可加 `-short` 跳过）

## 4. 去重入库

- [ ] 4.1 创建 `backend/internal/scheduler/store.go`，实现 `DedupeStore`：`SaveItems` 使用 `INSERT IGNORE` 批量写入 items 表（status=PENDING）、更新 `sources.last_fetched_at`；`EnqueueAIProcess` 将新增条目 ID 逐一推入 Asynq `ai:process` 队列（立即执行）
  - 涉及文件：`backend/internal/scheduler/store.go`（新建）
  - 覆盖需求：`rss-fetcher: 单 source 失败不影响其他`（错误隔离在 SaveItems 内）、`task-scheduler: ai:process 即时入队`
  - 验证：集成测试（testcontainers-go 起 MySQL + Redis）验证：3 条重复 URL 写入后 items 表仍只有 3 条；新写入后 Asynq 队列出现对应 ai:process 任务

- [ ] 4.2 在 `backend/internal/scheduler/store.go` 中实现单 source 失败隔离：批量抓取循环中捕获每个 source 的 error，写入 `sources.last_error`，继续下一个 source，不中断整体任务
  - 涉及文件：`backend/internal/scheduler/store.go`
  - 覆盖需求：`rss-fetcher: 单 source 失败不影响其他`
  - 验证：集成测试：3 个 source 中第 2 个 URL 返回 500，验证 source 1 和 3 数据写入，source 2 的 last_error 非空

## 5. Asynq 任务调度

- [ ] 5.1 创建 `backend/internal/scheduler/handlers.go`，实现 `fetch:rss` 和 `fetch:web` 的 Asynq task handler：从 DB 读取 enabled=true 的对应类型 source，调用对应 Fetcher，传给 DedupeStore
  - 涉及文件：`backend/internal/scheduler/handlers.go`（新建）
  - 覆盖需求：`task-scheduler: fetch:rss 周期任务`、`task-scheduler: fetch:web 周期任务`
  - 验证：`go build ./internal/scheduler/...` 零错误；handler 函数签名符合 `asynq.HandlerFunc`

- [ ] 5.1b 在 `backend/internal/scheduler/handlers.go` 中追加 `fetch:compensate` handler：查询 `status='PENDING' AND discovered_at < NOW() - INTERVAL 10 MINUTE` 的条目，批量 enqueue `ai:process`；每次扫描上限 100 条，避免单次任务过长
  - 涉及文件：`backend/internal/scheduler/handlers.go`（修改）
  - 覆盖需求：`task-scheduler: fetch:compensate 补偿扫描任务`
  - 验证：集成测试：预置一条 discovered_at=15 分钟前、status=PENDING 的条目，执行 handler，确认 ai:process 队列中出现该条目 ID；预置一条 discovered_at=3 分钟前的条目，执行 handler，确认队列中不出现

- [ ] 5.2 创建 `backend/internal/scheduler/cron.go`，使用 `asynq.Scheduler` 注册以下四个任务：`fetch:rss`（`@every 15m`）、`fetch:web`（`@every 1h`）、`fetch:compensate`（`@every 5m`，补偿扫描孤立 PENDING 条目）、`daily:generate`（`0 18 * * *` UTC，即 CST 02:00）；Scheduler 使用 `Asia/Shanghai` 时区配置
  - 涉及文件：`backend/internal/scheduler/cron.go`（新建）
  - 覆盖需求：`task-scheduler: fetch:rss 周期任务`、`task-scheduler: fetch:web 周期任务`、`task-scheduler: fetch:compensate 补偿扫描任务`、`task-scheduler: daily:generate Cron 任务`
  - 验证：`go build ./internal/scheduler/...` 零错误；Asynqmon UI 显示四个周期任务已注册；daily:generate 下次执行时间为次日 02:00 CST

- [ ] 5.3 修改 `backend/cmd/worker/main.go`，注册 fetch:rss、fetch:web、**fetch:compensate** 三个 handler，配置 Asynq server 的最大并发数（默认 10）和重试次数（3 次），并启动 Scheduler
  - 涉及文件：`backend/cmd/worker/main.go`（修改）
  - 覆盖需求：`task-scheduler: fetch:rss 周期任务`、`task-scheduler: fetch:web 周期任务`、`task-scheduler: fetch:compensate 补偿扫描任务`、`task-scheduler: 失败重试`
  - 验证：`go build ./cmd/worker/...` 零错误；`go run ./cmd/worker/main.go`（连接 Redis 后）Asynqmon 显示 worker 在线，且三个 handler 均已注册（手动 enqueue fetch:compensate 任务可被正常消费，不出现 unrecognized task 错误）

- [ ] 5.4 在 Asynq 任务配置中设置 MaxRetry=3 和指数退避（1s/5s/30s），通过 `asynq.Queue` 选项设置各队列优先级（default 队列用于 ai:process，低优先级队列用于 fetch）
  - 涉及文件：`backend/cmd/worker/main.go`、`backend/internal/scheduler/handlers.go`
  - 覆盖需求：`task-scheduler: 失败重试`
  - 验证：手动入队一个必然失败的 fetch:rss 任务，Asynqmon 中观察到 RetryCount 从 0 递增到 3，之后进入 Dead 状态

## 6. 最终验证

- [ ] 6.1 运行完整测试，启动 worker 观察真实 RSS 抓取
  - 涉及文件：无需修改
  - 覆盖需求：所有 specs
  - 验证：`cd backend && go test ./internal/fetcher/... ./internal/scheduler/...` 全部通过；`make dev-infra` 后手动触发 fetch:rss 任务，items 表新增记录，ai:process 队列出现对应任务数量
