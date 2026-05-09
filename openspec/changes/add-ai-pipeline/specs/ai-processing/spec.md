# AI 内容处理 规格变更

## ADDED Requirements

### Requirement: 并发处理摘要与评分

系统 SHALL 对同一条目并发调用摘要生成和评分+分类+标签，两个调用完成后合并结果，任意一个失败则整体失败。

#### Scenario: 并发调用成功

- GIVEN 条目 ID 已入队 ai:process
- WHEN Worker 消费该任务
- THEN 摘要和评分同时发起 AI 调用（通过 mock 观察调用时序），总耗时 < max(单次耗时) * 1.2

#### Scenario: 摘要调用失败

- GIVEN 摘要 AI 调用返回 error
- WHEN Worker 处理该任务
- THEN 任务失败，items.status 保持 PENDING，触发 Asynq 重试

### Requirement: 摘要生成规格

系统 SHALL 生成 100-150 字中文摘要，保留关键数字、模型名、公司名。

#### Scenario: 摘要字数约束

- GIVEN mock Provider 返回超出 150 字的摘要
- WHEN 写回 items.summary
- THEN items.summary 字数在 100-150 字之间（超出时截断到句号位置）

### Requirement: 评分+分类+标签

系统 SHALL 通过单次 `ChatJSON` 调用获取 score（0-100 整数）、category（5 类枚举之一）、tags（字符串数组）。

#### Scenario: 评分结果写回

- GIVEN ChatJSON 返回 `{"score": 85, "category": "ai-models", "tags": ["GPT", "OpenAI"]}`
- WHEN 合并写回 items 表
- THEN items.score=85，items.category='ai-models'，items.tags=["GPT","OpenAI"]（JSON）

#### Scenario: 非法 category 值

- GIVEN ChatJSON 返回 category="unknown-type"（不在枚举中）
- WHEN 写回
- THEN 任务失败，items.status=FAILED，error_msg 包含 "invalid category"

### Requirement: 精选判断与推荐理由

系统 SHALL 在 score >= 70 时将 is_selected 设为 true，并单独调用 AI 生成 50 字内推荐理由写入 reason；score < 70 时 is_selected=false，reason=NULL。

#### Scenario: 高分精选

- GIVEN 评分结果 score=85
- WHEN 管线完成
- THEN items.is_selected=true，items.reason 非空且长度 <= 50 字

#### Scenario: 低分非精选

- GIVEN 评分结果 score=65
- WHEN 管线完成
- THEN items.is_selected=false，items.reason=NULL

### Requirement: 处理完成状态

系统 SHALL 在所有 AI 步骤成功后将 items.status 设为 'DONE'，processed_at 设为当前时间。

#### Scenario: 处理完成

- GIVEN 所有 AI 调用均成功
- WHEN 写回完成
- THEN items.status='DONE'，items.processed_at 为非 null 时间

### Requirement: FAILED 状态

系统 SHALL 在 Asynq 重试 3 次全部失败后将 items.status 设为 'FAILED'，error_msg 记录最后一次错误。

#### Scenario: 三次失败后标 FAILED

- GIVEN mock Provider 始终返回 error
- WHEN Asynq 重试 3 次后放弃
- THEN items.status='FAILED'，items.error_msg 非空
