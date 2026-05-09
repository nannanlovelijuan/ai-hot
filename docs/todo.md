# 部署待办清单

## 1. 替换 RSSHub 地址

`scripts/seed_sources.sql` 中所有 X (Twitter) 账号源的 `feed_url` 当前为占位地址，需替换为实际部署的 RSSHub 实例：

```bash
# 将文件中所有 rsshub.example.com 替换为你的实际域名，例如：
sed -i 's|https://rsshub.example.com|https://rsshub.yourdomain.com|g' scripts/seed_sources.sql
```

> 如果不使用 X 源，可跳过此步骤，X 源行不会影响 RSS 源的正常工作。

---

## 2. 创建 `.env` 文件

在项目根目录创建 `.env`，填写以下环境变量：

```env
# AI Provider API Key（必填，worker 启动时检查）
DEEPSEEK_API_KEY=sk-xxxxxxxxxxxxxxxxxxxxxxxx

# 飞书 Webhook（可选，留空则日报生成后不推送）
FEISHU_WEBHOOK_URL=https://open.feishu.cn/open-apis/bot/v2/hook/xxxxxxxx

# 生产站点地址（用于飞书卡片的"查看完整日报"跳转链接）
SITE_URL=https://yourdomain.com
```

> 如果日报 Provider 不使用 DeepSeek，还需补充对应的 Key，例如 `OPENAI_API_KEY` 或 `CLAUDE_API_KEY`。

---

## 3. 构建前端 Web 产物

Nginx 静态文件来自 `frontend/build/web/`，需先在本地构建：

```bash
cd frontend
flutter build web --release
```

构建产物会输出到 `frontend/build/web/`，已通过 `docker-compose.yml` 挂载到 Nginx 容器。

---

## 4. 启动服务

```bash
docker compose up -d --build
```

首次启动时 MySQL 会自动执行：
- `scripts/init.sql`（建表）
- `scripts/seed_sources.sql`（写入 50+ 数据源）

---

## 5. E2E 验证

按顺序确认各服务正常：

```bash
# 5.1 健康检查
curl http://localhost/api/health
# 期望：{"status":"ok"}

# 5.2 确认数据源已写入
docker compose exec mysql mysql -uaihot -paihot aihot \
  -e "SELECT COUNT(*) FROM sources WHERE is_active = 1;"
# 期望：50+

# 5.3 手动触发一次 RSS 抓取（通过 asynqmon）
# 打开 http://localhost:8081，在 asynqmon 中检查队列任务是否正常入队/消费

# 5.4 确认条目写入
docker compose exec mysql mysql -uaihot -paihot aihot \
  -e "SELECT COUNT(*), status FROM items GROUP BY status;"

# 5.5 确认日报生成（等待当天 02:00 CST 调度，或手动写一条 DONE 状态条目后触发）
curl "http://localhost/api/public/daily"
```

---

## 6. 可选：配置 RSSHub

X (Twitter) 源需要独立部署 [RSSHub](https://docs.rsshub.app/deploy/)：

```bash
docker run -d \
  -p 1200:1200 \
  --name rsshub \
  diygod/rsshub
```

部署后将步骤 1 中的地址替换为 `http://<rsshub-host>:1200`，然后重新执行 seed SQL：

```bash
# 重新导入 seed（如已存在则 INSERT IGNORE 跳过）
docker compose exec -T mysql mysql -uaihot -paihot aihot < scripts/seed_sources.sql
```
