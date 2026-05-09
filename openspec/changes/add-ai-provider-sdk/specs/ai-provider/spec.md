# AI Provider 抽象层 规格变更

## ADDED Requirements

### Requirement: Provider 接口

系统 SHALL 在 `backend/packages/ai/provider.go` 定义 `Provider` 接口，包含 `Chat` 和 `ChatJSON` 两个方法。

#### Scenario: 接口定义存在

- GIVEN `packages/ai/provider.go` 已创建
- WHEN 编写代码 `var _ ai.Provider = (*ai.DeepSeekProvider)(nil)`
- THEN 编译通过，无接口未实现错误

### Requirement: DeepSeek 适配器

系统 SHALL 实现 `DeepSeekProvider`，调用 DeepSeek 官方 HTTP API（兼容 OpenAI 格式）。

#### Scenario: DeepSeek Chat 正常响应

- GIVEN mock HTTP server 返回 DeepSeek 格式的正确响应
- WHEN 调用 `provider.Chat(ctx, messages)`
- THEN 返回非空字符串，error 为 nil

#### Scenario: DeepSeek 429 限流处理

- GIVEN mock HTTP server 返回 429 状态码，`Retry-After: 5` header
- WHEN 调用 `provider.Chat(ctx, messages)`
- THEN 返回 `ProviderError`，`StatusCode = 429`，`RetryAfter = 5s`

### Requirement: Claude 适配器

系统 SHALL 实现 `ClaudeProvider`，调用 Anthropic Messages API（`/v1/messages`）。

#### Scenario: Claude Chat 正常响应

- GIVEN mock HTTP server 返回 Anthropic 格式的正确响应
- WHEN 调用 `provider.Chat(ctx, messages)`
- THEN 返回非空字符串，error 为 nil

### Requirement: OpenAI 适配器

系统 SHALL 实现 `OpenAIProvider`，调用 OpenAI Chat Completions API。

#### Scenario: OpenAI Chat 正常响应

- GIVEN mock HTTP server 返回 OpenAI 格式的正确响应
- WHEN 调用 `provider.Chat(ctx, messages)`
- THEN 返回非空字符串，error 为 nil

### Requirement: 工厂方法

系统 SHALL 提供 `New(name, apiKey, model string) (Provider, error)` 工厂方法，name 支持 "deepseek"、"claude"、"openai"。

#### Scenario: 已知 provider 返回正确类型

- GIVEN name = "deepseek"
- WHEN 调用 `ai.New("deepseek", "key", "deepseek-chat")`
- THEN 返回 `*DeepSeekProvider` 实例，error 为 nil

#### Scenario: 未知 provider 返回错误

- GIVEN name = "unknown-provider"
- WHEN 调用 `ai.New("unknown-provider", "key", "model")`
- THEN 返回 nil，error 非 nil，错误信息包含 "unknown provider"

### Requirement: ChatJSON 结构化输出

系统 SHALL 在 `ChatJSON` 实现中要求模型返回合法 JSON，并验证能被 `json.Unmarshal` 解析。

#### Scenario: ChatJSON 返回合法 JSON

- GIVEN mock HTTP server 返回 `{"score": 85, "category": "ai-models"}`
- WHEN 调用 `provider.ChatJSON(ctx, messages, schema)`
- THEN 返回 `[]byte`，`json.Valid(result) = true`

#### Scenario: ChatJSON 返回非 JSON 时报错

- GIVEN mock HTTP server 返回纯文本 "这是一段文字"
- WHEN 调用 `provider.ChatJSON(ctx, messages, schema)`
- THEN 返回 nil，error 非 nil

### Requirement: 超时控制

系统 SHALL 对每次 API 调用设置 30 秒超时（通过传入的 ctx 或内部 http.Client）。

#### Scenario: 调用超时

- GIVEN mock HTTP server 阻塞 35 秒不响应
- WHEN 调用 `provider.Chat(ctx, messages)`（ctx 无额外超时）
- THEN 30 秒内返回 error，error 包含 "timeout" 或 "deadline exceeded"
