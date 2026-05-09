package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const claudeEndpoint = "https://api.anthropic.com/v1/messages"

// ClaudeProvider 通过 Anthropic Messages API 实现 Provider 接口。
type ClaudeProvider struct {
	apiKey   string
	model    string
	client   *http.Client
	endpoint string // 测试时可覆盖
}

// NewClaudeProvider 创建一个 ClaudeProvider，HTTP client 超时 30 秒。
func NewClaudeProvider(apiKey, model string) *ClaudeProvider {
	return &ClaudeProvider{
		apiKey:   apiKey,
		model:    model,
		client:   &http.Client{Timeout: 30 * time.Second},
		endpoint: claudeEndpoint,
	}
}

func (p *ClaudeProvider) Chat(ctx context.Context, messages []Message) (string, error) {
	return p.doChat(ctx, messages)
}

func (p *ClaudeProvider) ChatJSON(ctx context.Context, messages []Message, schema string) (string, error) {
	augmented := injectJSONSchema(messages, schema)
	resp, err := p.doChat(ctx, augmented)
	if err != nil {
		return "", err
	}
	if !json.Valid([]byte(resp)) {
		return "", fmt.Errorf("invalid JSON response: %s", resp)
	}
	return resp, nil
}

func (p *ClaudeProvider) doChat(ctx context.Context, messages []Message) (string, error) {
	type reqMessage struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	type reqBody struct {
		Model     string       `json:"model"`
		MaxTokens int          `json:"max_tokens"`
		System    string       `json:"system,omitempty"`
		Messages  []reqMessage `json:"messages"`
	}

	var systemPrompt string
	var userMsgs []reqMessage
	for _, m := range messages {
		if m.Role == "system" {
			systemPrompt = m.Content
		} else {
			userMsgs = append(userMsgs, reqMessage{Role: m.Role, Content: m.Content})
		}
	}

	payload := reqBody{
		Model:     p.model,
		MaxTokens: 4096,
		System:    systemPrompt,
		Messages:  userMsgs,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("claude: marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.endpoint, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("claude: create request: %w", err)
	}
	req.Header.Set("x-api-key", p.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("claude: send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests {
		retryAfter := parseRetryAfter(resp.Header.Get("Retry-After"))
		return "", &ProviderError{
			StatusCode: resp.StatusCode,
			RetryAfter: retryAfter,
			Message:    "rate limited",
		}
	}

	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(resp.Body)
		return "", &ProviderError{
			StatusCode: resp.StatusCode,
			Message:    string(raw),
		}
	}

	var result struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("claude: decode response: %w", err)
	}
	if len(result.Content) == 0 {
		return "", fmt.Errorf("claude: empty content in response")
	}
	return result.Content[0].Text, nil
}
