# add-ai-pipeline：设计文档

## 推荐方案

Asynq Worker 消费 `ai:process` 任务，摘要生成和评分分类并发执行（`errgroup`），合并结果后判断精选阈值，写回 MySQL。日报生成为独立 Cron 任务，按 category 分组后 5 个 section 并发生成。Prompt 硬编码在各业务文件中，不做外部化（当前规模不需要 Prompt 管理系统）。

## 关键取舍

| 设计点 | 选择 | 理由 |
|---|---|---|
| 摘要+评分并发 | `errgroup` 并发调用 | 两个任务无依赖，并发节省约 50% 延迟 |
| 精选阈值 | 常量 70，不可配置 | 业务早期，硬编码更简单；如需调整直接改代码 |
| 日报 section 并发 | goroutine + channel | 5 个 section 生成互相独立，并发 5x 加速 |
| Prompt 位置 | 与 AI 业务文件并列（`internal/ai/`） | 方便迭代；不引入额外文件加载 |
| 日报时区 | Asia/Shanghai（CST） | 用户和内容均以中国时区为准 |
| 日报触发时间 | 每天 02:00 CST（原 00:00）| 给异步 AI 处理保留 2 小时宽限期；午夜前发布、凌晨处理完成的条目可被纳入 |
| 日报时间窗口基准 | `published_at` 在前一天 00:00-23:59 CST | 按原始发布时间归属，而非 AI 处理完成时间；触发延迟到 02:00 CST 已覆盖绝大多数延迟处理场景 |

## AI 处理管线数据流

```mermaid
flowchart TD
    Q[(Redis ai:process)] --> |task payload: itemID| Handler
    Handler --> DB1[(MySQL)] --> |获取 title + raw_content| Handler
    Handler --> |并发| G1[摘要生成\ndeepseek-chat]
    Handler --> |并发| G2[评分+分类+标签\ndeepseek-chat]
    G1 --> Merge[合并结果]
    G2 --> Merge
    Merge --> Threshold{score >= 70?}
    Threshold -- 是 --> Reason[推荐理由生成\ndeepseek-chat]
    Threshold -- 否 --> Write
    Reason --> Write[(写回 items\nstatus=DONE)]
    Write --> |失败| Retry[Asynq 重试\n最多 3 次]
    Retry --> |超限| FAILED[status=FAILED]
```

## Prompt 设计

**摘要 Prompt**（`internal/ai/summary.go`）：
```
你是一名 AI 行业分析师，请为以下文章生成 100-150 字的中文摘要。
要求：保留关键数字、模型名、公司名；不加主观评价。
文章标题：{title}
文章内容：{content[:2000]}
```

**评分+分类 Prompt**（`internal/ai/scoring.go`，JSON output）：
```json
{
  "score": 0-100,
  "category": "ai-models|ai-products|industry|paper|tip",
  "tags": ["tag1", "tag2"]
}
```
评分维度：信息量（30）、新颖性（30）、对 AI 从业者的相关性（40）

**推荐理由 Prompt**（`internal/ai/reason.go`）：
```
用 50 字内中文，说明这篇文章为什么值得 AI 从业者关注。不重复标题。
```

## 日报生成器设计

```mermaid
flowchart LR
    Cron["Cron 02:00 CST"] --> Gen[daily:generate handler]
    Gen --> |"前一天 published_at\n00:00-23:59 CST，status=DONE"| DB[(MySQL DONE items)]
    DB --> Group[按 category 分组]
    Group --> |goroutine × 5| S1[ai-models section]
    Group --> |goroutine × 5| S2[ai-products section]
    Group --> |goroutine × 5| S3[industry section]
    Group --> |goroutine × 5| S4[paper section]
    Group --> |goroutine × 5| S5[tip section]
    S1 & S2 & S3 & S4 & S5 --> Merge[合并 sections]
    Merge --> Daily[(写入 daily 表)]
```

daily.content JSON 结构：
```json
{
  "sections": [
    {
      "category": "ai-models",
      "title": "AI 模型",
      "items": [
        {
          "item_id": "uuid",
          "title": "...",
          "source": "...",
          "summary": "...",
          "url": "...",
          "score": 85
        }
      ]
    }
  ]
}
```

## 错误处理

- AI 调用失败（网络/限流）：Asynq 自动重试，最多 3 次，指数退避
- 第 3 次失败：更新 `items.status = 'FAILED'`，记录 `error_msg`
- 日报生成：某个 section 的 AI 调用失败，该 section 跳过（不阻断其他 section），日报仍写入
- 当天无 DONE 条目（category 为空）：跳过对应 section，不生成日报时保留空 sections 数组

## 测试策略

- 单条目处理：mock Provider，验证 DONE 状态 + 字段填充
- 精选路径：score=85 → is_selected=true + reason 有值
- 非精选路径：score=50 → is_selected=false + reason=NULL
- 重试：第 1、2 次 mock 返回 error，第 3 次成功，验证最终 DONE
- 超限：3 次均失败，验证 FAILED 状态
- 日报生成：mock 5 条不同 category 的 DONE 条目，验证 daily 表写入

## 兼容性

依赖 `add-ai-provider-sdk` 和 `add-data-fetcher` 完成后合并到主分支。
