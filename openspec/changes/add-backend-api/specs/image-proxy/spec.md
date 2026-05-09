# 图片代理 规格变更

## ADDED Requirements

### Requirement: 域名白名单校验

系统 SHALL 在处理图片代理请求前校验目标 URL 的域名是否在白名单中，白名单域名包括 `pbs.twimg.com`、`abs.twimg.com`、`huggingface.co`、`blogger.googleusercontent.com`，支持通过环境变量 `IMG_PROXY_WHITELIST` 扩展。

#### Scenario: 非白名单域名返回 403

- GIVEN 请求 URL 域名为 `evil.example.com`
- WHEN GET `/api/img-proxy?u=https://evil.example.com/img.jpg`
- THEN 响应状态码 403，body 为 ErrorResponse

#### Scenario: 白名单域名正常代理

- GIVEN 请求 URL 域名为 `pbs.twimg.com`
- WHEN GET `/api/img-proxy?u=https://pbs.twimg.com/media/xxx.jpg`
- THEN 响应状态码 200，Content-Type 为 `image/webp`

### Requirement: WebP 压缩

系统 SHALL 将代理的图片转换为 WebP 格式，quality=80，并在响应头设置 `Content-Type: image/webp`。

#### Scenario: 图片转为 WebP

- GIVEN 原始 URL 指向 PNG 图片
- WHEN 代理请求成功
- THEN 响应 Content-Type 为 `image/webp`，响应体为有效的 WebP 数据

### Requirement: 本地文件缓存

系统 SHALL 将代理并压缩后的图片缓存到本地文件系统，缓存有效期 7 天，命中缓存时直接从文件读取。

#### Scenario: 缓存命中

- GIVEN 同一图片 URL 已被代理并缓存
- WHEN 再次请求相同 URL
- THEN 响应来自本地缓存，不发起对原始 URL 的 HTTP 请求

### Requirement: HTTP 缓存响应头

系统 SHALL 在图片代理响应中设置 `Cache-Control: public, max-age=604800`。

#### Scenario: 缓存控制头

- GIVEN 图片代理请求成功
- WHEN 检查响应头
- THEN 包含 `Cache-Control: public, max-age=604800`

### Requirement: 图片代理限流

系统 SHALL 对 `/api/img-proxy` 端点限制每 IP 300 次/分钟，独立于其他 API 路由的限流配置。

#### Scenario: 图片代理超限

- GIVEN 同一 IP 在 1 分钟内发送 301 个图片代理请求
- WHEN 第 301 个请求到达
- THEN 响应状态码 429
