# integration-ops：设计文档

## 推荐方案

以 Docker Compose 为单一部署单元，Nginx 作为统一入口，Flutter Web 静态文件由 Nginx 直接服务，API 请求转发给 Gin server。飞书 Webhook 在日报生成完成后由 Worker 同步推送（不引入额外消息队列）。数据源通过 SQL 文件批量录入。

## 关键取舍

| 设计点 | 选择 | 理由 |
|---|---|---|
| Flutter Web 构建 | 多阶段 Dockerfile（flutter:stable 构建 → nginx:alpine 服务） | 将构建步骤内嵌到镜像，确保 compose up 真正自洽；无需宿主机预先准备产物 |
| 飞书推送时机 | daily:generate 成功后同步调用 | 简单；失败仅记录结构化日志，不影响日报写入 |
| Feedback 存储 | MySQL（新增 feedback 表） | 已有 MySQL，无需额外依赖 |
| 健康检查 | `/api/health` 端点 + Docker HEALTHCHECK | Compose 依赖顺序基于健康检查，而非 sleep |
| 监控 | Asynqmon + 手动查 MySQL | 早期规模不需要 Prometheus/Grafana |

## Docker Compose 完整服务图

```mermaid
flowchart TD
    Internet --> Nginx[nginx:alpine\n:80 / :443]
    Nginx --> |/api/*| API[api:8080\nGo Gin]
    Nginx --> |其他路径| Static[Flutter Web 静态文件]
    API --> MySQL[(mysql:8.0\n:3306)]
    API --> Redis[(redis:7-alpine\n:6379)]
    Worker[worker\nGo Asynq] --> MySQL
    Worker --> Redis
    Worker --> |日报推送| Feishu[飞书 Webhook]
    Asynqmon[hibiken/asynqmon\n:8081] --> Redis
```

## Flutter Web 多阶段构建

```dockerfile
# frontend/Dockerfile
FROM ghcr.io/cirruslabs/flutter:stable AS builder
WORKDIR /app
COPY pubspec.* ./
RUN flutter pub get
COPY . .
RUN flutter build web --release --dart-define=USE_FIXTURES=false

FROM nginx:alpine
COPY --from=builder /app/build/web /usr/share/nginx/html
COPY nginx.conf /etc/nginx/conf.d/default.conf
```

Docker Compose 中 `nginx` 服务直接 `build: ./frontend`，无需外部挂载产物目录。`docker compose up -d` 会先构建前端镜像，保证"单一部署单元"语义成立。

> 构建缓存说明：`flutter pub get` 层单独拆出，依赖不变时可命中缓存；CI 中建议用 `--cache-from` 加速。

## Nginx 配置要点

```nginx
server {
  listen 80;

  # API 反代
  location /api/ {
    proxy_pass http://api:8080;
    proxy_set_header Host $host;
  }

  # RSS Feed
  location /feed { proxy_pass http://api:8080; }
  location /rss   { proxy_pass http://api:8080; }

  # 图片代理缓存
  location /api/img-proxy {
    proxy_pass http://api:8080;
    proxy_cache img_cache;
    proxy_cache_valid 200 7d;
  }

  # Flutter SPA（必须放最后）
  location / {
    root /usr/share/nginx/html;
    try_files $uri /index.html;
  }
}
```

## 飞书推送实现

```go
// internal/notifier/feishu.go
type FeishuNotifier struct {
    webhookURL string
    httpClient *http.Client
}

// 消息格式：飞书交互式卡片
func (n *FeishuNotifier) SendDailyReport(report *model.Daily) error {
    card := buildInteractiveCard(report) // 标题 + section 列表 + 跳转按钮
    payload := map[string]any{
        "msg_type": "interactive",
        "card":     card,
    }
    // POST webhookURL
}
```

日报生成完成后在 `internal/ai/daily.go` 调用：

```go
if err := feishuNotifier.SendDailyReport(daily); err != nil {
    logger.Error("飞书推送失败", zap.Error(err)) // 不影响主流程
}
```

## 数据源录入格式

```sql
-- scripts/seed_sources.sql
INSERT INTO sources (id, type, name, config, enabled, fetch_interval) VALUES
  (UUID(), 'RSS', 'Hugging Face Blog',
   '{"url": "https://huggingface.co/blog/feed.xml"}', TRUE, 15),
  (UUID(), 'RSS', 'OpenAI Blog',
   '{"url": "https://openai.com/blog/rss.xml"}', TRUE, 15),
  -- ... 20+ 条
  (UUID(), 'RSS', 'X @sama (via RSSHub)',
   '{"url": "https://<rsshub-host>/twitter/user/sama"}', TRUE, 15);
  -- ... 30+ 条 X 账号
```

## 端到端验证步骤

```mermaid
flowchart TD
    S1[docker compose up -d] --> S2[检查所有容器 healthy]
    S2 --> S3[mysql < seed_sources.sql]
    S3 --> S4[等待 fetch:rss Cron 触发\n或手动 enqueue fetch:rss]
    S4 --> S5{items 表有数据?}
    S5 -- 否 --> Fail1[查 worker 日志]
    S5 -- 是 --> S6{DONE 条目 >= 10?}
    S6 -- 否 --> Fail2[查 ai:process 队列积压]
    S6 -- 是 --> S7[手动触发 daily:generate]
    S7 --> S8{daily 表有记录?} 
    S8 -- 是 --> S9[访问 Flutter Web]
    S9 --> S10[飞书群收到推送]
    S10 --> Done[✓ 上线]
```

## 错误处理

- 容器启动失败：Compose healthcheck 失败时打印日志，不自动重启（避免掩盖问题）
- 数据源抓取全部失败：检查网络出口和 DNS
- AI 队列积压：检查 DEEPSEEK_API_KEY 和限流情况

## 测试策略

- 链路测试：按 PLAN.md 中 5 条验证链路逐一执行
- 边界场景：手动构造重复 URL / 非白名单图片 / 非法游标，验证预期行为
- RSS 订阅：在 Reeder 中添加 `/feed`，确认可正常更新

## 兼容性

所有 Wave 1+2 change 合并到主分支后执行本 change。
