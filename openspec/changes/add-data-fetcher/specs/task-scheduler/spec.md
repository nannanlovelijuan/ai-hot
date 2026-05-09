# 任务调度系统 规格变更

## ADDED Requirements

### Requirement: fetch:rss 周期任务

系统 SHALL 注册 `fetch:rss` Asynq 周期任务，每 15 分钟执行一次，遍历全部 `enabled=true` 且 `type='RSS'` 的 source。

#### Scenario: fetch:rss 入队

- GIVEN Asynq scheduler 已启动
- WHEN 等待 15 分钟（或手动触发）
- THEN Asynqmon 中出现 fetch:rss 任务记录

### Requirement: fetch:web 周期任务

系统 SHALL 注册 `fetch:web` Asynq 周期任务，每 60 分钟执行一次，遍历全部 `enabled=true` 且 `type='WEB'` 的 source。

#### Scenario: fetch:web 间隔正确

- GIVEN Asynq scheduler 已启动
- WHEN 观察连续两次 fetch:web 任务执行时间
- THEN 间隔为 60 ± 1 分钟

### Requirement: ai:process 即时入队

系统 SHALL 在新条目写入 items 表后，立即将该条目 ID 作为 payload 推入 `ai:process` 队列。

#### Scenario: 新条目触发 AI 队列

- GIVEN fetch:rss 任务抓取到 3 条新条目
- WHEN 3 条写入 items 表（status=PENDING）
- THEN Asynqmon 的 ai:process 队列中出现 3 个对应任务

### Requirement: daily:generate Cron 任务

系统 SHALL 注册 `daily:generate` Cron 任务，每天 02:00 CST（UTC 18:00）执行一次，为异步 AI 处理保留 2 小时宽限期。

#### Scenario: daily:generate Cron 时间正确

- GIVEN Asynq scheduler 已注册 daily:generate
- WHEN 查看 Asynqmon 的 scheduled 任务列表
- THEN 下次执行时间为次日 02:00 CST

### Requirement: fetch:compensate 补偿扫描任务

系统 SHALL 注册 `fetch:compensate` Asynq 周期任务，每 5 分钟执行一次，扫描 `status='PENDING' AND discovered_at < NOW() - INTERVAL 10 MINUTE` 的孤立条目并将其 ID 重新推入 `ai:process` 队列。

#### Scenario: 补偿扫描发现孤立条目

- GIVEN items 表中存在一条 `status='PENDING'`、`discovered_at` 为 15 分钟前的记录
- AND 该条目从未出现在 ai:process 队列中（模拟入队失败）
- WHEN fetch:compensate 任务执行
- THEN Asynqmon 的 ai:process 队列中出现该条目 ID 对应的任务

#### Scenario: 正常处理中的条目不被误补偿

- GIVEN items 表中存在一条 `status='PENDING'`、`discovered_at` 为 3 分钟前的记录
- WHEN fetch:compensate 任务执行
- THEN ai:process 队列中不出现该条目（10 分钟宽限期内不触发补偿）

#### Scenario: 已完成条目不被重复入队

- GIVEN items 表中存在一条 `status='DONE'`、`discovered_at` 为 30 分钟前的记录
- WHEN fetch:compensate 任务执行
- THEN ai:process 队列中不出现该条目

### Requirement: 失败重试

系统 SHALL 对 fetch 类任务配置最多 3 次重试，退避策略为指数退避（1s/5s/30s）。

#### Scenario: 任务失败重试

- GIVEN fetch:rss handler 返回 error
- WHEN 任务失败
- THEN Asynqmon 中该任务状态为 Retry，RetryCount 递增，下次执行时间符合退避间隔
