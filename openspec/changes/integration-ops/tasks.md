# 实现任务

## 1. Docker Compose 生产配置

- [ ] 1.1 更新 `docker-compose.yml`，为所有服务添加 `restart: unless-stopped` 和 HEALTHCHECK：mysql 用 `mysqladmin ping`、redis 用 `redis-cli ping`、asynqmon 用 HTTP GET；补充 api 和 worker 两个服务（使用 Go 构建镜像），api 健康检查调用 `GET /api/health`
  - 涉及文件：`docker-compose.yml`（修改）
  - 覆盖需求：`deployment: Docker Compose 生产配置`
  - 验证：`docker compose up -d && sleep 30 && docker compose ps` 所有服务显示 `(healthy)`

- [ ] 1.2 添加 `GET /api/health` 端点到 `backend/cmd/api/main.go`（返回 `{"status":"ok"}`，不依赖 DB 连接）
  - 涉及文件：`backend/cmd/api/main.go`（修改）
  - 覆盖需求：`deployment: API 服务健康端点`
  - 验证：`curl http://localhost:8080/api/health` 返回 200 + `{"status":"ok"}`

- [ ] 1.3 在 api 和 worker 启动时检查必要环境变量（DB_DSN、REDIS_URL、DEEPSEEK_API_KEY），任意缺失时打印 `"缺少必要环境变量: <varname>"` 并 `os.Exit(1)`
  - 涉及文件：`backend/cmd/api/main.go`（修改）、`backend/cmd/worker/main.go`（修改）
  - 覆盖需求：`deployment: 环境变量完整性`
  - 验证：取消设置 DB_DSN 后 `go run ./cmd/api/main.go`，进程立即退出（exitCode=1），stdout 含"缺少必要环境变量: DB_DSN"

## 2. Nginx 配置

- [ ] 2.1 创建 `nginx/nginx.conf`：`/api/` 路由 `proxy_pass http://api:8080`；`/feed`、`/rss`、`/rss.xml`、`/feed.xml` 路由代理到 api；`/api/img-proxy` 配置 `proxy_cache img_cache` + `proxy_cache_valid 200 7d`；`location /` 配置 `root /usr/share/nginx/html` + `try_files $uri /index.html`
  - 涉及文件：`nginx/nginx.conf`（新建）
  - 覆盖需求：`deployment: Nginx 反向代理`
  - 验证：启动 Nginx 容器后 `curl -L https://<domain>/daily/2026-05-09` 返回 Flutter SPA 的 index.html（状态码 200）；`curl https://<domain>/api/public/items` 响应来自 Go API

- [ ] 2.2 在 `docker-compose.yml` 中添加 nginx 服务，挂载 `./nginx/nginx.conf` 和 Flutter Web 构建产物目录，端口 80（和可选 443）
  - 涉及文件：`docker-compose.yml`（修改）
  - 覆盖需求：`deployment: Nginx 反向代理`
  - 验证：`docker compose up -d nginx` 无错误；Nginx 访问日志在 `docker compose logs nginx` 中可见

## 3. 飞书 Webhook

- [ ] 3.1 创建 `backend/internal/notifier/feishu.go`，实现 `FeishuNotifier`：`SendDailyReport(report *model.Daily) error`，构建飞书交互式卡片（`msg_type: "interactive"`），卡片含日报日期标题、各 section 摘要（前 3 条条目标题）和跳转按钮（href 指向 `https://<domain>/daily/<date>`）；POST 到 `FEISHU_WEBHOOK_URL`，超时 10 秒
  - 涉及文件：`backend/internal/notifier/feishu.go`（新建）
  - 覆盖需求：`deployment: 飞书 Webhook 推送`
  - 验证：配置真实 Webhook URL 后手动调用 `FeishuNotifier.SendDailyReport(mockReport)` 飞书群收到卡片

- [ ] 3.2 在 `backend/internal/ai/daily.go` 的 `GenerateDaily` 成功写入 daily 表后调用 `feishuNotifier.SendDailyReport`，错误仅记录日志（`zap.L().Error`），不影响函数返回值
  - 涉及文件：`backend/internal/ai/daily.go`（修改）
  - 覆盖需求：`deployment: 飞书推送失败不阻断`
  - 验证：mock `FeishuNotifier` 返回 error 后 `GenerateDaily` 仍返回 nil（日报已写入）；日志输出包含"飞书推送失败"

## 4. 数据源初始化

- [ ] 4.1 在 `scripts/seed_sources.sql` 中录入至少 20 条 RSS 源（IT之家、HF Blog、Google AI Blog、Apple ML Research、OpenAI Blog、Anthropic Research、Cursor Blog、Claude Code Releases 等）和至少 30 条 X 账号 RSSHub RSS 源；格式为标准 INSERT INTO sources 语句
  - 涉及文件：`scripts/seed_sources.sql`（修改，填充内容）
  - 覆盖需求：`deployment: 数据源初始化`
  - 验证：`mysql aihot < scripts/seed_sources.sql` 零 SQL 错误；`SELECT COUNT(*) FROM sources` 返回 >= 50

## 5. 端到端链路验证

- [ ] 5.1 验证抓取→入库链路：执行 seed_sources.sql 后触发 fetch:rss，确认 items 表新增记录，重复 URL 不新增
  - 涉及文件：无需修改
  - 覆盖需求：`e2e-testing: 抓取→入库链路验证`
  - 验证：`SELECT COUNT(*) FROM items` > 0；手动再次触发 fetch:rss 后 COUNT 不变（所有 URL 已存在）

- [ ] 5.2 验证 AI 处理链路：等待 Worker 处理完成，确认 DONE 率 > 95%
  - 涉及文件：无需修改
  - 覆盖需求：`e2e-testing: AI 处理链路验证`
  - 验证：`SELECT status, COUNT(*) FROM items GROUP BY status` 结果中 DONE / (DONE+FAILED) > 0.95

- [ ] 5.3 验证 API 响应和边界场景：items API 结构校验、游标翻页无重复、非白名单图片代理返回 403、RSS 可订阅
  - 涉及文件：无需修改
  - 覆盖需求：`e2e-testing: API 响应验证`、`e2e-testing: 边界场景验证`
  - 验证：`curl http://localhost:8080/api/public/items | python3 -m json.tool` 无错误（合法 JSON）；`curl "http://localhost:8080/api/img-proxy?u=https://evil.com/img.jpg"` 返回 403；在 Reeder 中添加 `/feed` 成功订阅

- [ ] 5.4 验证日报生成和飞书推送：手动触发 daily:generate，确认 daily 表新增记录，飞书群收到卡片
  - 涉及文件：无需修改
  - 覆盖需求：`e2e-testing: 边界场景验证`（空日报跳过）、`deployment: 飞书 Webhook 推送`
  - 验证：`SELECT COUNT(*) FROM daily` > 0；飞书群收到标题含日期的交互卡片；清空 items 表后再触发 daily:generate，daily 表无新记录

## 6. 上线检查清单核对

- [ ] 6.1 逐项核对 PLAN.md 中的上线检查清单，全部通过后标记 done
  - 涉及文件：无需修改
  - 覆盖需求：所有 e2e-testing 和 deployment specs 成功标准
  - 验证：PLAN.md 上线检查清单中"基础设施"、"数据链路"、"API 层"、"前端"、"推送"各项目全部手动确认通过；`docker compose ps` 全部 healthy
