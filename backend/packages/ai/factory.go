package ai

import (
	"fmt"
	"strings"
)

// New 根据 name 创建对应厂商的 Provider。
// name 大小写不敏感，支持 "deepseek"、"claude"、"openai"。
func New(name, apiKey, model string) (Provider, error) {
	switch strings.ToLower(name) {
	case "deepseek":
		return NewDeepSeekProvider(apiKey, model), nil
	case "claude":
		return NewClaudeProvider(apiKey, model), nil
	case "openai":
		return NewOpenAIProvider(apiKey, model), nil
	default:
		return nil, fmt.Errorf("unknown provider: %q", name)
	}
}
