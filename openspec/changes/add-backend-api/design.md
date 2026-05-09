# add-backend-api：设计文档

## 推荐方案

Gin 框架 + 分层架构（handler → service → repository/store）。缓存层内嵌在 service 中，通过 Redis 管理。游标分页使用 keyset pagination（published_at + id 双列），避免 OFFSET 大页性能问题。RSS 输出和图片代理保留独立路由入口，但实现仍保持薄 handler，由 helper/service 承担主要逻辑。

## 关键取舍

| 设计点 | 选择 | 理由 |
|---|---|---|
| 分页方式 | Keyset（游标） | 百万级数据 OFFSET 退化为全表扫；游标稳定，支持实时插入 |
| 缓存粒度 | 精选首页 5min，带参数 2min，搜索不缓存 | 搜索结果多变，缓存收益低；首页刷新率高 |
| 图片代理缓存 | 本地文件系统（7 天） | 避免重复下载；WebP 压缩后体积减小 60%+ |
| RSS 生成 | gorilla/feeds | 标准 RSS 2.0 输出，成熟稳定 |

## 路由设计

> `/api/public/items` 支持的查询参数：`mode`、`category`、`source_type`、`since`、`q`、`take`、`cursor`

```
GET  /api/public/items           → handler.ListItems
GET  /api/public/daily           → handler.GetLatestDaily
GET  /api/public/daily/:date     → handler.GetDailyByDate
GET  /api/public/dailies         → handler.ListDailies
GET  /api/img-proxy              → handler.ImageProxy
POST /api/feedback               → handler.CreateFeedback
GET  /feed                       → handler.FeedSelected
GET  /feed/all                   → handler.FeedAll
GET  /feed/daily                 → handler.FeedDaily
GET  /rss                        → redirect /feed
GET  /feed.xml                   → redirect /feed
GET  /rss.xml                    → redirect /feed
```

## 游标分页设计

游标 = base64(JSON{"pa":"<published_at RFC3339>","id":"<uuid>"})

```sql
-- 第一页
SELECT * FROM items
WHERE is_selected = 1
ORDER BY published_at DESC, id DESC
LIMIT 40;

-- 后续页（游标解码后）
SELECT * FROM items
WHERE is_selected = 1
  AND (published_at < ? OR (published_at = ? AND id < ?))
ORDER BY published_at DESC, id DESC
LIMIT 40;
```

## 缓存策略

```mermaid
flowchart LR
    Req[GET /items] --> Service
    Service --> Cache{Redis 有缓存?}
    Cache -- 命中 --> Resp[返回]
    Cache -- 未命中 --> DB[(MySQL)]
    DB --> |结果| Cache
    Cache --> Resp
```

缓存 Key 规则：
- `items:selected:v1` → 精选首页（无参数），TTL 5min
- `items:q:<hash(params)>` → 带参数，TTL 2min
- 搜索（含 `q=`）→ 不缓存

## 图片代理设计

```mermaid
flowchart LR
    Req["GET /api/img-proxy?u=<url>"] --> Whitelist{域名在白名单?}
    Whitelist -- 否 --> 403
    Whitelist -- 是 --> LocalCache{本地文件存在?}
    LocalCache -- 是 --> Resp[返回文件]
    LocalCache -- 否 --> Fetch[HTTP GET 原图]
    Fetch --> WebP[go-webp 压缩 quality=80]
    WebP --> Save[写本地缓存]
    Save --> Resp
```

白名单域名：`pbs.twimg.com`, `abs.twimg.com`, `huggingface.co`, `blogger.googleusercontent.com`（可通过环境变量扩展）

## 中间件栈

```
请求
  → CORS（允许所有来源）
  → 结构化日志（zap，记录 latency / status / path）
  → 限流（sliding window，per-IP）
    - API 路由：100 req/min
    - /api/img-proxy：300 req/min
  → handler
```

## 错误处理

所有 handler 统一返回：
```json
{"error": "message", "code": "ERROR_CODE"}
```

- 游标非法：解码失败时视为第一页，返回 200
- 全文搜索空结果：返回 `{"items": [], "next_cursor": null}`
- 图片代理下载失败：返回 502

## 测试策略

- handler 层：`httptest.NewRecorder` + 服务层 mock，验证响应结构和状态码
- service 层：集成测试（testcontainers-go 起 MySQL），验证分页游标正确性
- 限流：并发 110 个请求，验证第 101 个返回 429
- 图片代理：非白名单 URL 验证 403

## 兼容性

首次实现，无历史接口需要兼容。
