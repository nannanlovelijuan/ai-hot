# add-data-fetcher：设计文档

## 推荐方案

RSS 和网页抓取器均实现统一 `Fetcher` 接口，Asynq 任务调度器统一管理执行时间。新条目入库后立即将 `ai:process` 任务推入队列（fire-and-forget）。X/Twitter 通过外部 RSSHub 实例暴露标准 RSS，复用 RSS 抓取器，不单独实现 X API 对接。

## 关键取舍

| 设计点 | 选择 | 理由 |
|---|---|---|
| 网页抓取降级策略 | goquery 优先，chromedp 降级 | 大多数静态页 goquery 够用；chromedp 启动慢，仅按需调用 |
| 去重机制 | `INSERT IGNORE`（URL UNIQUE 索引） | 最简单，MySQL 层保证，无需应用层检查 |
| 任务触发 | 抓取完成后同步写队列；写队列失败由状态补偿扫描兜底 | MySQL 与 Redis 无跨系统事务，fire-and-forget 无法保证原子性；需补偿扫描覆盖漏队条目 |
| Source 配置 | JSON 列（`sources.config`）存 URL/选择器 | 无需频繁加字段，支持不同类型 source 的差异化配置 |
| `fetch_interval` 字段 | 当前阶段不读取，以全局 Cron 间隔为准 | 字段保留供后续按 source 动态调度使用；当前实现固定间隔，避免引入每 source 独立 Cron 的复杂度 |

## 组件与职责

```mermaid
classDiagram
    class Fetcher {
        <<interface>>
        +Fetch(ctx, source Source) ([]RawItem, error)
    }
    class RSSFetcher {
        -client *http.Client
        +Fetch()
    }
    class WebFetcher {
        -staticClient *http.Client
        +Fetch()
        -fetchWithChromedp(ctx, url, selector) (string, error)
    }
    class Scheduler {
        +RegisterHandlers(srv *asynq.Server)
        +EnqueuePeriodicTasks(c *asynq.Client)
    }
    class DedupeStore {
        +SaveItems(items []RawItem) (newCount int, error)
        +EnqueueAIProcess(itemIDs []string) error
    }
    Fetcher <|.. RSSFetcher
    Fetcher <|.. WebFetcher
    Scheduler --> Fetcher
    Scheduler --> DedupeStore
```

## 任务队列设计

| 队列名 | 触发方式 | 执行间隔 | Handler |
|---|---|---|---|
| `fetch:rss` | Asynq Cron | 15 分钟（全局默认，忽略 `sources.fetch_interval`） | 遍历 type=RSS 的 sources，调用 RSSFetcher |
| `fetch:web` | Asynq Cron | 60 分钟（全局默认，忽略 `sources.fetch_interval`） | 遍历 type=WEB 的 sources，调用 WebFetcher |
| `fetch:compensate` | Asynq Cron | 5 分钟 | 扫描 PENDING 孤立条目，重新 enqueue ai:process |
| `ai:process` | fetch handler 内主动 enqueue / compensate 兜底 | 即时 | 由 add-ai-pipeline 实现 handler |
| `daily:generate` | Asynq Cron | 每天 02:00 CST | 由 add-ai-pipeline 实现 handler |

## 数据流

```mermaid
flowchart TD
    Cron15m["Cron 15min"] --> FetchRSS["fetch:rss handler"]
    Cron60m["Cron 60min"] --> FetchWeb["fetch:web handler"]
    FetchRSS --> RSSFetcher
    FetchWeb --> WebFetcher
    RSSFetcher --> |RawItems| DedupeStore
    WebFetcher --> |RawItems| DedupeStore
    DedupeStore --> |INSERT IGNORE| DB[(MySQL items)]
    DedupeStore --> |新条目 ID| Queue[(Redis ai:process)]
```

## 状态补偿扫描

MySQL 与 Redis 之间不存在跨系统事务。`DedupeStore.SaveItems` 执行 `INSERT IGNORE` 成功后，`EnqueueAIProcess` 写 Redis 有可能失败，导致条目永久停留在 `status='PENDING'`，且因 URL UNIQUE 索引无法被重新发现。

补偿方案：新增 `fetch:compensate` Cron 任务，每 5 分钟扫描一次 `items` 表中 `status='PENDING' AND discovered_at < NOW() - INTERVAL 10 MINUTE` 的孤立条目，重新 enqueue `ai:process`。

```mermaid
flowchart TD
    Cron5m["Cron 5min"] --> Scan["fetch:compensate handler"]
    Scan --> |"SELECT id WHERE status=PENDING\nAND discovered_at < NOW()-10min"| DB[(MySQL items)]
    DB --> |孤立条目 IDs| Enqueue[EnqueueAIProcess]
    Enqueue --> Queue[(Redis ai:process)]
```

| 队列名 | 触发方式 | 执行间隔 | Handler |
|---|---|---|---|
| `fetch:compensate` | Asynq Cron | 5 分钟 | 扫描 PENDING 孤立条目，重新入队 `ai:process` |

> `ai:process` handler 本身幂等（处理完成后更新 status=DONE，重复消费无副作用），补偿入队不会产生重复处理。

## RSSFetcher 实现细节

```go
// internal/fetcher/rss.go
type RSSFetcher struct {
    client *http.Client // timeout: 10s
}

func (f *RSSFetcher) Fetch(ctx context.Context, src model.Source) ([]RawItem, error) {
    // 1. gofeed.NewParser().ParseURLWithContext
    // 2. 映射 feed.Items → []RawItem
    // 3. published_at 优先取 item.PublishedParsed，回退 item.UpdatedParsed
}
```

## WebFetcher 降级逻辑

```mermaid
flowchart LR
    A[HTTP GET] --> B{状态码 200?}
    B -- 是 --> C[goquery 提取]
    C --> D{内容非空?}
    D -- 是 --> E[返回 RawItem]
    D -- 否 --> F[chromedp 无头浏览器]
    B -- 否 --> F
    F --> G[等待选择器出现]
    G --> E
```

## 错误处理

- 单个 source 抓取失败：记录 `sources.last_error`，不影响其他 source
- Asynq 任务失败：重试 3 次，指数退避（1s / 5s / 30s）
- chromedp 超时：30 秒上限，超时视为失败，记录 error

## 测试策略

- RSSFetcher：`httptest.NewServer` 提供静态 RSS XML，验证解析结果
- WebFetcher（静态）：mock HTTP server 提供 HTML，验证选择器提取
- DedupeStore：集成测试，验证重复 URL 不新增记录、新条目入队
- Scheduler：单元测试验证 handler 注册，不实际运行 cron

## 兼容性

无已有数据，首次建立。
