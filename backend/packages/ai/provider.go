// Package ai 提供统一的多厂商 AI Provider 接口。
package ai

import (
	"context"
	"fmt"
	"time"
)

// Message 表示一条对话消息。
type Message struct {
	Role    string
	Content string
}

// Provider 是统一的 AI 对话接口。
type Provider interface {
	// Chat 发送对话并返回文本响应。
	Chat(ctx context.Context, messages []Message) (string, error)
	// ChatJSON 发送对话，注入 JSON Schema 约束并验证响应合法性。
	ChatJSON(ctx context.Context, messages []Message, schema string) (string, error)
}

// ProviderError 表示来自 AI Provider 的可结构化错误（如限流）。
type ProviderError struct {
	StatusCode int
	RetryAfter time.Duration
	Message    string
}

func (e *ProviderError) Error() string {
	return fmt.Sprintf("provider error %d: %s", e.StatusCode, e.Message)
}
