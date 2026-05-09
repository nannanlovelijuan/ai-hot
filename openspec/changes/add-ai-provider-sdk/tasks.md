# 实现任务

## 1. 接口与类型定义

- [x] 1.1 创建 `backend/packages/ai/provider.go`，定义 `Message` 结构体（Role、Content 字段）、`Provider` 接口（Chat、ChatJSON 两个方法）、`ProviderError` 结构体（StatusCode int、RetryAfter time.Duration、Message string）
  - 涉及文件：`backend/packages/ai/provider.go`（新建）
  - 覆盖需求：`ai-provider: Provider 接口`
  - 验证：`cd backend && go build ./packages/ai/...` 零错误；在任意文件写 `var _ ai.Provider = (*ai.DeepSeekProvider)(nil)` 能检测到接口未实现（此步完成前预期报错）

## 2. 适配器实现

- [x] 2.1 创建 `backend/packages/ai/deepseek.go`，实现 `DeepSeekProvider`，内部使用标准 `net/http` 调用 DeepSeek `/v1/chat/completions`（兼容 OpenAI 格式），HTTP client 设置 30 秒超时；正确解析 429 响应的 `Retry-After` header 为 `ProviderError.RetryAfter`
  - 涉及文件：`backend/packages/ai/deepseek.go`（新建）
  - 覆盖需求：`ai-provider: DeepSeek 适配器`
  - 验证：单元测试（见 2.4）通过；`var _ ai.Provider = (*ai.DeepSeekProvider)(nil)` 编译通过

- [x] 2.2 创建 `backend/packages/ai/claude.go`，实现 `ClaudeProvider`，调用 Anthropic Messages API `/v1/messages`，请求头包含 `x-api-key` 和 `anthropic-version: 2023-06-01`，响应解析 `content[0].text` 字段
  - 涉及文件：`backend/packages/ai/claude.go`（新建）
  - 覆盖需求：`ai-provider: Claude 适配器`
  - 验证：单元测试通过；`var _ ai.Provider = (*ai.ClaudeProvider)(nil)` 编译通过

- [x] 2.3 创建 `backend/packages/ai/openai.go`，实现 `OpenAIProvider`，调用 `/v1/chat/completions`，逻辑与 DeepSeek 适配器相似但使用 `Authorization: Bearer` 头
  - 涉及文件：`backend/packages/ai/openai.go`（新建）
  - 覆盖需求：`ai-provider: OpenAI 适配器`
  - 验证：单元测试通过；`var _ ai.Provider = (*ai.OpenAIProvider)(nil)` 编译通过

## 3. ChatJSON 实现

- [x] 3.1 在三个适配器中实现 `ChatJSON`：在 system message 中注入 JSON Schema 约束（"请以 JSON 格式回复，符合以下 schema：{schema}"），收到响应后调用 `json.Valid()` 验证，无效时返回 error（不重试）
  - 涉及文件：`backend/packages/ai/deepseek.go`、`backend/packages/ai/claude.go`、`backend/packages/ai/openai.go`
  - 覆盖需求：`ai-provider: ChatJSON 结构化输出`
  - 验证：单元测试中 mock 返回非 JSON 文本时，`ChatJSON` 返回非 nil error

## 4. 工厂方法

- [x] 4.1 创建 `backend/packages/ai/factory.go`，实现 `New(name, apiKey, model string) (Provider, error)`，name 支持 "deepseek"、"claude"、"openai"，未知 name 返回包含 "unknown provider" 的 error
  - 涉及文件：`backend/packages/ai/factory.go`（新建）
  - 覆盖需求：`ai-provider: 工厂方法`
  - 验证：`ai.New("deepseek", "key", "model")` 返回 `*DeepSeekProvider`；`ai.New("unknown", "", "")` 返回非 nil error，message 含 "unknown provider"

## 5. 单元测试

- [x] 5.1 创建 `backend/packages/ai/deepseek_test.go`，使用 `httptest.NewServer` 覆盖四个场景：正常 Chat 响应、429 响应（验证 RetryAfter=5s）、超时（mock 阻塞 35 秒，context 30s 超时）、ChatJSON 返回非 JSON 时报错
  - 涉及文件：`backend/packages/ai/deepseek_test.go`（新建）
  - 覆盖需求：`ai-provider: DeepSeek 适配器`、`ai-provider: 超时控制`、`ai-provider: ChatJSON 结构化输出`
  - 验证：`cd backend && go test ./packages/ai/... -v -run TestDeepSeek` 全部通过

- [x] 5.2 创建 `backend/packages/ai/claude_test.go` 和 `backend/packages/ai/openai_test.go`，各覆盖正常响应场景（mock 对应格式的 HTTP response）
  - 涉及文件：`backend/packages/ai/claude_test.go`、`backend/packages/ai/openai_test.go`（新建）
  - 覆盖需求：`ai-provider: Claude 适配器`、`ai-provider: OpenAI 适配器`
  - 验证：`cd backend && go test ./packages/ai/...` 全部通过，无 skip

- [x] 5.3 创建 `backend/packages/ai/factory_test.go`，测试已知和未知 provider name 两种情况
  - 涉及文件：`backend/packages/ai/factory_test.go`（新建）
  - 覆盖需求：`ai-provider: 工厂方法`
  - 验证：`go test ./packages/ai/... -run TestFactory` 通过

## 6. 最终验证

- [x] 6.1 执行全量测试，确认覆盖率和无直接 SDK 导入
  - 涉及文件：无需修改
  - 覆盖需求：所有 specs
  - 验证：`cd backend && go test ./packages/ai/... -v` 全部 PASS；`grep -r "github.com/anthropics\|github.com/openai\|deepseek" backend/packages/ai/*.go | grep import` 无输出（不依赖厂商 SDK）
