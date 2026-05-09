# 实现任务

## 1. Prompt 定义

- [ ] 1.1 创建 `backend/internal/ai/summary.go`，定义摘要生成 Prompt 常量和 `GenerateSummary(ctx, provider, title, content string) (string, error)` 函数：Prompt 要求 100-150 字中文摘要，保留关键数字/模型名/公司名；若返回超过 150 字则截断到最后一个句号位置
  - 涉及文件：`backend/internal/ai/summary.go`（新建）
  - 覆盖需求：`ai-processing: 摘要生成规格`
  - 验证：单元测试（mock Provider 返回 200 字文本）验证截断后长度 <= 150 字

- [ ] 1.2 创建 `backend/internal/ai/scoring.go`，定义 `ScoreResult` 结构体（Score int、Category string、Tags []string）和 `ScoreAndClassify(ctx, provider, title, content string) (ScoreResult, error)` 函数：使用 `ChatJSON` 单次调用获取结果；Category 不在枚举范围时返回 error（"invalid category: %s"）
  - 涉及文件：`backend/internal/ai/scoring.go`（新建）
  - 覆盖需求：`ai-processing: 评分+分类+标签`
  - 验证：单元测试（mock 返回 `{"score":85,"category":"ai-models","tags":["GPT"]}`）验证字段正确解析；mock 返回非法 category 时返回 error

- [ ] 1.3 创建 `backend/internal/ai/reason.go`，定义 `GenerateReason(ctx, provider, title, summary string) (string, error)` 函数：Prompt 要求 50 字内中文推荐理由，不重复标题
  - 涉及文件：`backend/internal/ai/reason.go`（新建）
  - 覆盖需求：`ai-processing: 精选判断与推荐理由`
  - 验证：`go build ./internal/ai/...` 零错误

## 2. AI 处理管线 Worker

- [ ] 2.1 创建 `backend/internal/ai/pipeline.go`，实现 `ProcessItem(ctx, db, summaryProvider, scoringProvider, reasonProvider Provider, itemID string) error`：
  1. 从 DB 读取 item（title + raw_content 前 2000 字）
  2. 用 `errgroup` 并发调用 `GenerateSummary` 和 `ScoreAndClassify`
  3. 合并结果写入 item 字段
  4. score >= 70 时调用 `GenerateReason`，设 is_selected=true；否则 is_selected=false，reason=NULL
  5. 写回 DB：status=DONE，processed_at=now()
  - 涉及文件：`backend/internal/ai/pipeline.go`（新建）
  - 覆盖需求：`ai-processing: 并发处理摘要与评分`、`ai-processing: 精选判断与推荐理由`、`ai-processing: 处理完成状态`
  - 验证：单元测试（mock Provider）验证：score=85 时 is_selected=true + reason 非空；score=65 时 is_selected=false + reason=NULL；status=DONE + processed_at 非 null

- [ ] 2.2 创建 `backend/internal/scheduler/ai_handler.go`，实现 `ai:process` 的 Asynq task handler：解析 payload 中的 itemID，调用 `pipeline.ProcessItem`；任务函数签名为 `func(ctx context.Context, t *asynq.Task) error`
  - 涉及文件：`backend/internal/scheduler/ai_handler.go`（新建）
  - 覆盖需求：`ai-processing: FAILED 状态`（Asynq 重试 3 次后 handler 持续返回 error，Asynq 自动进入 Dead 状态）
  - 验证：`go build ./internal/scheduler/...` 零错误

- [ ] 2.3 修改 `backend/cmd/worker/main.go`，注册 `ai:process` handler，从环境变量创建三个 Provider 实例（summaryProvider、scoringProvider、reasonProvider）
  - 涉及文件：`backend/cmd/worker/main.go`（修改）
  - 覆盖需求：`ai-processing: 并发处理摘要与评分`
  - 验证：`go build ./cmd/worker/...` 零错误；向 ai:process 队列推入真实条目 ID，10 分钟内 status 变为 DONE

## 3. FAILED 状态写回

- [ ] 3.1 在 `backend/internal/ai/pipeline.go` 的 handler 中，在 Asynq 的 `OnFailure` 钩子或 task handler 最终失败路径（重试超限）中更新 `items.status='FAILED'` 和 `items.error_msg`（最后一次错误信息）
  - 涉及文件：`backend/internal/ai/pipeline.go`（修改）、`backend/internal/scheduler/ai_handler.go`（修改）
  - 覆盖需求：`ai-processing: FAILED 状态`
  - 验证：集成测试：mock Provider 始终返回 error，3 次重试后 DB 中 items.status='FAILED'，items.error_msg 非空

## 4. 日报生成器

- [ ] 4.1 创建 `backend/internal/ai/daily.go`，实现 `GenerateDaily(ctx, db, provider Provider, date string) (*model.Daily, error)`：
  1. 读取前一天 00:00-23:59 CST 之间 status='DONE' 的全部条目
  2. 按 category 分组（5 类）
  3. 使用 `goroutine + WaitGroup` 并发生成各 section（每个 section 调用 provider.Chat 生成摘要列表）
  4. 无条目的 category 跳过（不生成空 section）
  5. 合并写入 daily 表（INSERT IGNORE 防止重复）
  6. 无任何 DONE 条目时返回 nil（跳过生成）
  - 涉及文件：`backend/internal/ai/daily.go`（新建）
  - 覆盖需求：`daily-generator: Cron 触发时间`（注册逻辑在此函数被调用）、`daily-generator: 日报时间窗口`、`daily-generator: 按 category 分组并发生成`、`daily-generator: 写入 daily 表`、`daily-generator: 已存在同日日报时不覆盖`、`daily-generator: 空日报跳过`
  - 验证：单元测试（mock 5 类各 3 条 DONE 条目）验证 daily.content.sections 包含 5 个 section；mock 仅有 2 类条目时 sections 只有 2 项；无条目时返回 nil 且 daily 表无新记录

- [ ] 4.2 创建 `backend/internal/scheduler/daily_handler.go`，实现 `daily:generate` Asynq task handler，调用 `ai.GenerateDaily`，日志记录生成结果
  - 涉及文件：`backend/internal/scheduler/daily_handler.go`（新建）
  - 覆盖需求：`daily-generator: Cron 触发时间`
  - 验证：`go build ./internal/scheduler/...` 零错误

- [ ] 4.3 修改 `backend/cmd/worker/main.go`，注册 `daily:generate` handler
  - 涉及文件：`backend/cmd/worker/main.go`（修改）
  - 覆盖需求：`daily-generator: Cron 触发时间`
  - 验证：`go build ./cmd/worker/...` 零错误；手动调用 `daily:generate` 后 daily 表新增记录

## 5. 测试

- [ ] 5.1 创建 `backend/internal/ai/pipeline_test.go`，覆盖：正常路径（score=85, is_selected=true）、低分路径（score=65, is_selected=false）、摘要失败导致任务失败、重试 3 次超限后 status=FAILED
  - 涉及文件：`backend/internal/ai/pipeline_test.go`（新建）
  - 覆盖需求：`ai-processing: 并发处理摘要与评分`、`ai-processing: 精选判断与推荐理由`、`ai-processing: 处理完成状态`、`ai-processing: FAILED 状态`
  - 验证：`go test ./internal/ai/... -v` 全部通过

- [ ] 5.2 创建 `backend/internal/ai/daily_test.go`，覆盖：5 类条目生成 5 section、2 类条目生成 2 section、无条目跳过生成、重复日期 INSERT IGNORE
  - 涉及文件：`backend/internal/ai/daily_test.go`（新建）
  - 覆盖需求：`daily-generator: 按 category 分组并发生成`、`daily-generator: 空日报跳过`、`daily-generator: 已存在同日日报时不覆盖`
  - 验证：`go test ./internal/ai/... -run TestDaily` 全部通过

## 6. 最终验证

- [ ] 6.1 端到端链路验证
  - 涉及文件：无需修改
  - 覆盖需求：所有 specs 成功标准
  - 验证：插入 1 条 PENDING 条目 → ai:process 入队 → Worker 处理 → status=DONE，summary/score/category 有值；score>=70 时 is_selected=true；手动触发 daily:generate → daily 表新增记录
