# 端到端测试 规格变更

## ADDED Requirements

### Requirement: 抓取→入库链路验证

系统 SHALL 验证从 RSS 抓取到条目写入 items 表的完整链路，确认重复 URL 被静默丢弃。

#### Scenario: 新条目入库

- GIVEN Docker Compose 全服务启动，seed_sources.sql 已执行
- WHEN 手动触发 fetch:rss 任务（或等待 15 分钟）
- THEN items 表记录数 > 0，全部新记录 status='PENDING'

#### Scenario: 重复 URL 丢弃

- GIVEN items 表已有 URL 为 A 的记录
- WHEN 再次抓取相同 source（会返回相同 URL A）
- THEN items 表中 URL A 的记录仍只有 1 条

### Requirement: AI 处理链路验证

系统 SHALL 验证 ai:process 队列被正常消费，FAILED 率 < 5%。

#### Scenario: AI 处理完成

- GIVEN items 表有 PENDING 记录
- WHEN 等待 Worker 处理完成（最多 30 分钟）
- THEN DONE 记录数 / 总记录数 > 95%

### Requirement: API 响应验证

系统 SHALL 验证全部公开 API 端点返回符合 OpenAPI Schema 的响应。

#### Scenario: Items API 结构验证

- GIVEN items 表有 DONE 记录
- WHEN GET `/api/public/items`
- THEN 响应 JSON 通过 OpenAPI Schema 验证（redocly 或 ajv）

#### Scenario: 游标分页正确

- GIVEN 共 100 条精选记录
- WHEN 使用 next_cursor 翻页 3 次
- THEN 3 次返回的记录合计 <= 120，无重复 id

### Requirement: 边界场景验证

系统 SHALL 通过以下边界场景验证：

#### Scenario: 图片代理白名单

- GIVEN 请求非白名单域名图片
- WHEN GET `/api/img-proxy?u=https://malicious.example.com/img.jpg`
- THEN 响应 403

#### Scenario: 空日报处理

- GIVEN 手动清空昨天的 DONE 条目
- WHEN 手动触发 daily:generate
- THEN daily 表无新记录，飞书群无推送

#### Scenario: RSS 订阅可用

- GIVEN `/feed` 端点已部署
- WHEN 在 Reeder 中添加订阅 URL
- THEN 成功订阅，显示频道名和条目
