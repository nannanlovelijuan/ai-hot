# API 合约 规格变更

## ADDED Requirements

### Requirement: OpenAPI 3.1 文档

系统 SHALL 在 `openapi/openapi.yaml` 提供符合 OpenAPI 3.1 规范的 API 文档，覆盖全部公开端点。

#### Scenario: OpenAPI 文档校验通过

- GIVEN `openapi/openapi.yaml` 已创建
- WHEN 执行 `redocly lint openapi/openapi.yaml`
- THEN 退出码为 0，无任何 error 或 warning

### Requirement: Items 端点 Schema

系统 SHALL 在 OpenAPI 文档中定义 `GET /api/public/items` 端点，响应 Schema 包含 `items`（数组）和 `next_cursor`（可为 null 的 string）字段。

#### Scenario: Items 响应 Schema

- GIVEN openapi.yaml 已定义 `/api/public/items`
- WHEN 查看 `components/schemas/ItemsResponse`
- THEN 包含 `items: array of $ref Item` 和 `next_cursor: string | null`

### Requirement: Item Schema 字段完整性

系统 SHALL 在 OpenAPI 文档中定义 `Item` Schema，包含以下必填字段：id、title、url、source_id、source_name、published_at、summary、category、score、is_selected、tags、media_urls、status。

#### Scenario: Item Schema 完整

- GIVEN openapi.yaml 已定义 `components/schemas/Item`
- WHEN 检查 required 字段列表
- THEN 包含上述全部必填字段

### Requirement: Daily 端点 Schema

系统 SHALL 在 OpenAPI 文档中定义 `GET /api/public/daily` 和 `GET /api/public/daily/{date}` 端点，响应为 `DailyReport` Schema（含 sections 数组）。

#### Scenario: DailyReport Schema

- GIVEN openapi.yaml 已定义 `components/schemas/DailyReport`
- WHEN 检查 sections 字段
- THEN 类型为 array，items 为 `$ref DailySection`
- AND DailySection 包含 category、title、items 字段

### Requirement: 错误响应 Schema

系统 SHALL 定义统一 `ErrorResponse` Schema，包含 `error`（string）和 `code`（string）字段，并在所有端点的 4xx/5xx 响应中引用。

#### Scenario: 错误响应一致性

- GIVEN openapi.yaml 已定义所有端点
- WHEN 检查每个端点的 400、403、429、500 响应
- THEN 均引用 `$ref: '#/components/schemas/ErrorResponse'`
