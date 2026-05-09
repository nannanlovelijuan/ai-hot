# add-ai-provider-sdk：设计文档

## 推荐方案

定义 `Provider` 接口，每个厂商实现该接口，由程序入口读取环境变量并实例化对应实现，再显式注入调用方。接口只暴露两个方法：`Chat`（普通对话）和 `ChatJSON`（强制 JSON 输出），覆盖所有当前业务需求（摘要/评分/日报）。

## 关键取舍

| 设计点 | 选择 | 理由 |
|---|---|---|
| 接口粒度 | 2 个方法（Chat + ChatJSON） | 业务只需这两种调用模式；过细拆分增加接口维护成本 |
| HTTP 客户端 | 标准库 `net/http` + 自定义超时 | 避免引入额外依赖；各厂商 API 格式差异由适配器内部处理 |
| 错误类型 | 自定义 `ProviderError`（含 StatusCode + RetryAfter） | Asynq 重试需要根据错误类型判断是否退避 |
| 测试方案 | `httptest.NewServer` mock HTTP | 不消耗真实 API，CI 可运行 |

## 组件与职责

```mermaid
classDiagram
    class Provider {
        <<interface>>
        +Chat(ctx, messages) (string, error)
        +ChatJSON(ctx, messages, schema) ([]byte, error)
    }
    class DeepSeekProvider {
        -apiKey string
        -model string
        -httpClient *http.Client
        +Chat()
        +ChatJSON()
    }
    class ClaudeProvider {
        -apiKey string
        -model string
        +Chat()
        +ChatJSON()
    }
    class OpenAIProvider {
        -apiKey string
        -model string
        +Chat()
        +ChatJSON()
    }
    class Factory {
        +New(name, apiKey, model) Provider
    }
    Provider <|.. DeepSeekProvider
    Provider <|.. ClaudeProvider
    Provider <|.. OpenAIProvider
    Factory ..> Provider
```

## 接口定义

```go
// packages/ai/provider.go
type Message struct {
    Role    string // "system" | "user" | "assistant"
    Content string
}

type Provider interface {
    // Chat 返回模型文本输出
    Chat(ctx context.Context, messages []Message) (string, error)
    // ChatJSON 返回符合 schema 的 JSON bytes；schema 为 JSON Schema 字符串
    ChatJSON(ctx context.Context, messages []Message, schema string) ([]byte, error)
}

type ProviderError struct {
    StatusCode int
    RetryAfter time.Duration // 0 表示无需退避
    Message    string
}
```

## 工厂方法

```go
// packages/ai/factory.go
// New 根据 name 返回对应 Provider 实现
// name: "deepseek" | "claude" | "openai"
func New(name, apiKey, model string) (Provider, error)
```

调用方（add-ai-pipeline）在程序入口按如下模式创建并处理错误。`apiKey` 按 provider 名称解析，规则为环境变量 `<UPPER(PROVIDER)>_API_KEY`（如 `AI_SUMMARY_PROVIDER=deepseek` → `DEEPSEEK_API_KEY`）：

```go
// packages/ai/factory.go 提供辅助函数
// ResolveAPIKey 按约定返回 <UPPER(name)>_API_KEY 的环境变量值
func ResolveAPIKey(name string) string {
    return os.Getenv(strings.ToUpper(name) + "_API_KEY")
}
```

```go
// 调用方示例
providerName := os.Getenv("AI_SUMMARY_PROVIDER") // e.g. "deepseek" / "openai" / "claude"
summaryProvider, err := ai.New(
    providerName,
    ai.ResolveAPIKey(providerName), // DEEPSEEK_API_KEY / OPENAI_API_KEY / CLAUDE_API_KEY
    os.Getenv("AI_SUMMARY_MODEL"),
)
if err != nil {
    return fmt.Errorf("create summary provider: %w", err)
}
```

所需环境变量示例（`.env`）：
```
AI_SUMMARY_PROVIDER=deepseek
AI_SUMMARY_MODEL=deepseek-chat
DEEPSEEK_API_KEY=sk-xxx

# 切换到 OpenAI 只需改：
# AI_SUMMARY_PROVIDER=openai
# AI_SUMMARY_MODEL=gpt-4o
# OPENAI_API_KEY=sk-yyy
```

## 数据流

```mermaid
sequenceDiagram
    participant W as Worker
    participant F as Factory
    participant P as Provider(DeepSeek)
    participant API as DeepSeek API

    W->>F: New("deepseek", key, model)
    F->>P: &DeepSeekProvider{}
    W->>P: ChatJSON(ctx, messages, schema)
    P->>API: POST /v1/chat/completions
    API-->>P: {"choices": [...]}
    P-->>W: []byte (JSON)
```

## 错误处理

- HTTP 429（限流）：解析 `Retry-After` header，设置 `ProviderError.RetryAfter`，由 Asynq 的退避策略处理
- HTTP 5xx：包装为 `ProviderError`，触发重试
- JSON 解析失败：返回 error，不重试（视为模型输出格式问题）
- 超时（10 秒默认）：context cancel，返回 error

## 测试策略

每个适配器：
- 正常响应测试（mock HTTP 返回正确格式）
- 429 响应测试（验证 RetryAfter 解析）
- 超时测试（mock HTTP 阻塞，context 超时）
- ChatJSON 返回非 JSON 时的错误处理

工厂方法：
- 已知 provider name 返回正确类型
- 未知 provider name 返回 error
- `ResolveAPIKey("deepseek")` 返回 `DEEPSEEK_API_KEY` 的值；`ResolveAPIKey("openai")` 返回 `OPENAI_API_KEY` 的值

## 兼容性

纯新增模块，无兼容性要求。
