# 部署配置 规格变更

## ADDED Requirements

### Requirement: Docker Compose 生产配置

系统 SHALL 在 docker-compose.yml 中为所有服务配置 HEALTHCHECK 和 `restart: unless-stopped`。

#### Scenario: 服务健康检查

- GIVEN docker compose up -d
- WHEN 执行 `docker compose ps`
- THEN 所有服务状态显示 "(healthy)" 而非 "(starting)"

#### Scenario: API 服务健康端点

- GIVEN api 容器已启动
- WHEN GET `http://localhost:8080/api/health`
- THEN 响应 200，body 为 `{"status":"ok"}`

### Requirement: Nginx 反向代理

系统 SHALL 配置 Nginx，Flutter SPA 使用 `try_files $uri /index.html`，API 使用 `proxy_pass http://api:8080`，图片代理端点配置 `proxy_cache`。

#### Scenario: SPA 路由直接访问

- GIVEN Nginx 已配置 try_files
- WHEN 浏览器直接访问 `https://<domain>/daily/2026-05-09`（非根路径）
- THEN Nginx 返回 index.html，Flutter 路由正确处理，不返回 404

#### Scenario: API 代理

- GIVEN Nginx 已配置
- WHEN GET `https://<domain>/api/public/items`
- THEN 请求被代理到 api 容器，返回正确 JSON

### Requirement: 飞书 Webhook 推送

系统 SHALL 在日报生成成功后向 `FEISHU_WEBHOOK_URL` 发送飞书交互式卡片消息，消息包含日报标题、各 section 摘要和跳转按钮。推送失败不影响日报写入。

#### Scenario: 飞书推送成功

- GIVEN FEISHU_WEBHOOK_URL 已配置，日报生成完成
- WHEN daily:generate 任务执行
- THEN 飞书群在 1 分钟内收到包含日报标题的交互式卡片

#### Scenario: 飞书推送失败不阻断

- GIVEN FEISHU_WEBHOOK_URL 指向无效地址
- WHEN daily:generate 执行
- THEN daily 表记录正常写入，Worker 日志记录推送失败错误，任务状态为成功

### Requirement: 环境变量完整性

系统 SHALL 在 api 和 worker 启动时检查必要环境变量（DB_DSN、REDIS_URL、DEEPSEEK_API_KEY），缺失时打印明确错误并退出，exitCode != 0。

#### Scenario: 缺少必要环境变量

- GIVEN 启动 api 容器时未设置 DB_DSN
- WHEN 容器启动
- THEN 容器立即退出（exitCode=1），日志输出 "缺少必要环境变量: DB_DSN"

### Requirement: 数据源初始化

系统 SHALL 提供 `scripts/seed_sources.sql`，包含至少 20 条 RSS 源和 30 条 X 账号（通过 RSSHub），可直接执行导入 sources 表。

#### Scenario: 数据源导入

- GIVEN MySQL 已运行，sources 表已创建
- WHEN 执行 `mysql aihot < scripts/seed_sources.sql`
- THEN sources 表有 50+ 条记录，无 SQL 错误
