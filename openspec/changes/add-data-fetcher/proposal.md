# add-data-fetcher：数据抓取层

## 背景

AI HOT 的内容来自 RSS Feed（IT之家、HF Blog、OpenAI Blog 等）和无 RSS 的官网（如 Runway）。需要定期自动抓取、去重入库，并将新条目投入 AI 处理队列。

## 目标

- 实现 RSS/Atom 统一抓取器（gofeed），支持 RSS 2.0 / Atom
- 实现网页抓取器（goquery 静态 + chromedp 降级）
- 实现 Asynq 任务调度：fetch:rss（15min）/ fetch:web（60min）/ ai:process（即时）/ daily:generate（Cron 00:00）
- 实现 INSERT IGNORE 去重入库，新条目自动入 ai-queue

## 非目标

- 不实现 AI 处理逻辑（属于 add-ai-pipeline）
- 不录入初始数据源（属于 integration-ops）
- X/Twitter 抓取依赖外部 RSSHub 实例，本 change 仅保证 RSS 抓取器可以消费 RSSHub 输出的标准 RSS

## 影响范围

- 新增 `backend/internal/fetcher/`（rss.go、web.go）
- 新增 `backend/internal/scheduler/`（任务定义 + 注册）
- 修改 `backend/cmd/worker/main.go`（注册 handler）

## 成功标准

- 抓取 Hugging Face Blog RSS 后 items 表有新记录
- 重复 URL 二次抓取不产生新记录（INSERT IGNORE 生效）
- 新条目写入后 ai:process 任务出现在 Asynq 队列
- Asynqmon UI（8081）可以看到队列状态
