# Daily API 规格变更

## ADDED Requirements

### Requirement: 最新日报端点

系统 SHALL 实现 `GET /api/public/daily`，返回 daily 表中 date 字段最大的一条记录。

#### Scenario: 获取最新日报

- GIVEN daily 表有 2026-05-08 和 2026-05-09 两条记录
- WHEN GET `/api/public/daily`
- THEN 响应为 date=2026-05-09 的日报，状态码 200

#### Scenario: 无日报时

- GIVEN daily 表为空
- WHEN GET `/api/public/daily`
- THEN 响应状态码 404，body 为 ErrorResponse

### Requirement: 指定日期日报端点

系统 SHALL 实现 `GET /api/public/daily/:date`，`:date` 格式为 `YYYY-MM-DD`。

#### Scenario: 指定日期存在

- GIVEN daily 表有 date=2026-05-08 的记录
- WHEN GET `/api/public/daily/2026-05-08`
- THEN 响应为该日报，状态码 200

#### Scenario: 指定日期不存在

- GIVEN daily 表无 date=2026-01-01 的记录
- WHEN GET `/api/public/daily/2026-01-01`
- THEN 响应状态码 404

#### Scenario: 日期格式非法

- GIVEN date 参数为 "2026/05/08"（斜杠格式）
- WHEN GET `/api/public/daily/2026/05/08`
- THEN 响应状态码 400

### Requirement: 日报列表端点

系统 SHALL 实现 `GET /api/public/dailies?take=N`，按 date 降序返回最多 N 条日报摘要（不含 content 字段）。

#### Scenario: 日报列表

- GIVEN daily 表有 30 条记录
- WHEN GET `/api/public/dailies?take=10`
- THEN 响应包含 10 条记录，按 date 降序，每条含 id、date、generated_at 但不含 content

### Requirement: Redis 缓存

系统 SHALL 对日报端点缓存 1 小时。

#### Scenario: 日报缓存

- GIVEN 第一次请求 `/api/public/daily` 已被缓存
- WHEN 5 分钟内发起相同请求
- THEN 从 Redis 返回，不查询 MySQL
