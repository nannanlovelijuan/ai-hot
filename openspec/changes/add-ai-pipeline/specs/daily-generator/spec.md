# 日报生成器 规格变更

## ADDED Requirements

### Requirement: Cron 触发时间

系统 SHALL 在每天 02:00 CST（UTC 18:00）自动触发 daily:generate 任务，为异步 AI 处理保留 2 小时宽限期。

#### Scenario: Cron 时区正确

- GIVEN Asynq scheduler 已注册 daily:generate（Asia/Shanghai 时区）
- WHEN 查看 Asynqmon scheduled 列表
- THEN 下次执行时间为次日 02:00 Asia/Shanghai

### Requirement: 日报时间窗口

系统 SHALL 处理前一天 00:00:00 CST 到 23:59:59 CST 之间 status='DONE' 的全部条目。

#### Scenario: 时间窗口边界

- GIVEN 条目 A published_at = 前一天 23:59:00 CST（DONE）
- AND 条目 B published_at = 今天 00:00:01 CST（DONE）
- WHEN 日报生成
- THEN 日报 sections 包含条目 A，不包含条目 B

### Requirement: 按 category 分组并发生成

系统 SHALL 按 5 个 category 分组后并发调用 AI 生成各 section 内容，全部完成后合并写入 daily 表。

#### Scenario: 5 个 section 并发

- GIVEN 当天有 ai-models、ai-products、industry、paper、tip 各 3 条 DONE 条目
- WHEN 日报生成
- THEN daily.content.sections 包含 5 个 section，每个 section 含对应 category 的条目

#### Scenario: 某 category 无条目

- GIVEN 当天无 paper 类条目
- WHEN 日报生成
- THEN daily.content.sections 中无 paper section（不生成空 section）

### Requirement: 写入 daily 表

系统 SHALL 将生成结果写入 daily 表，date 为前一天的 YYYY-MM-DD，content 为 JSON 格式的 sections 数组。

#### Scenario: 日报写入成功

- GIVEN 日报生成完成
- WHEN 查询 daily 表
- THEN 存在 date = 昨天日期的记录，content 为合法 JSON，包含 sections 数组

#### Scenario: 已存在同日日报时不自动覆盖

- GIVEN daily 表中已有昨天日期的记录
- WHEN daily:generate 再次触发（无 --force 标志）
- THEN 任务跳过生成（INSERT IGNORE），不修改已有记录

#### Scenario: 强制重跑补跑当日日报

- GIVEN daily 表中已有昨天日期的记录，但发现有漏处理条目
- WHEN 手动执行 daily:generate 并传入 force=true payload
- THEN 查询同一时间窗口的最新 DONE 条目，重新生成并覆盖（INSERT ... ON DUPLICATE KEY UPDATE）

### Requirement: 空日报跳过

系统 SHALL 在当天无任何 DONE 条目时跳过日报生成，不写入 daily 表，不触发飞书推送。

#### Scenario: 无内容时跳过

- GIVEN 昨天无 status='DONE' 的条目
- WHEN daily:generate 触发
- THEN daily 表无新记录，日志记录 "跳过日报生成：无内容"
