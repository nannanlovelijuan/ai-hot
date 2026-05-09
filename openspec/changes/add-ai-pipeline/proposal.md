# add-ai-pipeline：AI 内容处理管线

## 背景

数据抓取层将新条目写入 ai:process 队列后，需要 Worker 消费并完成 AI 处理：生成中文摘要、评分分类、为高分条目生成推荐理由，最后在每天 00:00 生成当日日报写入 daily 表。

## 目标

- 实现 ai:process 队列消费者：摘要生成 ‖ 评分+分类+标签（并发），合并后判断是否精选，生成推荐理由
- 实现 daily:generate Cron 任务：取前一天 DONE 条目，按 category 分组，5 个 section 并发生成日报，写入 daily 表
- 错误处理：Asynq 重试 3 次，超限标记 FAILED，不阻塞队列

## 非目标

- 不实现 AI Provider 适配器（属于 add-ai-provider-sdk）
- 不实现飞书推送（属于 integration-ops）
- 不实现 Prompt 版本管理系统

## 影响范围

- 新增 `backend/internal/ai/`（summary.go、scoring.go、reason.go、daily.go）
- 修改 `backend/cmd/worker/main.go`（注册 ai:process + daily:generate handler）

## 成功标准

- 单条 PENDING 条目经 Worker 处理后 status = DONE，summary / score / category / tags 均有值
- score >= 70 的条目 is_selected = true，reason 有值
- score < 70 的条目 is_selected = false，reason 为 NULL
- 手动触发 daily:generate 后 daily 表新增一条，content JSON 含 5 个 section
- AI 调用超时（mock 10s+）时 Asynq 重试，第 3 次失败后 status = FAILED
