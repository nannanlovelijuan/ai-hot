# add-backend-api：后端 HTTP API 层

## 背景

Flutter 前端和 RSS 订阅者需要通过标准 HTTP API 访问内容数据。API 层需要支持游标分页、全文搜索、图片代理（含 WebP 压缩）、RSS XML 输出，并通过 Redis 缓存控制延迟。

## 目标

- 实现 `/api/public/items` 游标分页 + 全文搜索端点
- 实现 `/api/public/daily*` 日报读取端点
- 实现 `/api/img-proxy` 图片代理（白名单 + WebP 压缩 + 7 天文件缓存）
- 实现 `/feed*` RSS 2.0 XML 输出（精选 / 全部 / 日报）
- 实现限流中间件（100 req/min API，300 req/min 图片代理）
- 实现 Redis 缓存（精选首页 5 分钟，带参数 2 分钟，搜索不缓存）

## 非目标

- 不实现写入端点（数据写入由 worker 完成）
- 不实现管理后台 API
- 不实现认证（全部端点公开）

## 影响范围

- 新增 `backend/internal/handler/`（items.go、daily.go、proxy.go、feed.go）
- 新增 `backend/internal/service/`（items.go、daily.go）
- 新增 `backend/internal/middleware/`（ratelimit.go、cors.go、logger.go）
- 修改 `backend/cmd/api/main.go`（注册路由）

## 成功标准

- `GET /api/public/items` 返回符合 OpenAPI Schema 的 JSON
- 游标分页：第二页游标解码后等于上一页最后条目的 (published_at, id)
- 全文搜索：`?q=GPT` 返回标题或摘要含 GPT 的条目
- 图片代理：非白名单域名返回 403
- RSS：`/feed` 可被 Reeder 正常订阅
- 超过限流阈值返回 429
