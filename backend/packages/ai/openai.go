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

const openaiEndpoint = "https://api.openai.com/v1/chat/completions"

// OpenAIProvider 通过 OpenAI Chat Completions API 实现 Provider 接口。
type OpenAIProvider struct {
	apiKey   string
	model    string
	client   *http.Client
	endpoint string // 测试时可覆盖
}

// NewOpenAIProvider 创建一个 OpenAIProvider，HTTP client 超时 30 秒。
func NewOpenAIProvider(apiKey, model string) *OpenAIProvider {
	return &OpenAIProvider{
		apiKey:   apiKey,
		model:    model,
		client:   &http.Client{Timeout: 30 * time.Second},
		endpoint: openaiEndpoint,
	}
}

func (p *OpenAIProvider) Chat(ctx context.Context, messages []Message) (string, error) {
	return p.doChat(ctx, messages)
}

func (p *OpenAIProvider) ChatJSON(ctx context.Context, messages []Message, schema string) (string, error) {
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

func (p *OpenAIProvider) doChat(ctx context.Context, messages []Message) (string, error) {
	type reqMessage struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	type reqBody struct {
		Model    string       `json:"model"`
		Messages []reqMessage `json:"messages"`
	}

	msgs := make([]reqMessage, len(messages))
	for i, m := range messages {
		msgs[i] = reqMessage{Role: m.Role, Content: m.Content}
	}

	body, err := json.Marshal(reqBody{Model: p.model, Messages: msgs})
	if err != nil {
		return "", fmt.Errorf("openai: marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.endpoint, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("openai: create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+p.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("openai: send request: %w", err)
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
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("openai: decode response: %w", err)
	}
	if len(result.Choices) == 0 {
		return "", fmt.Errorf("openai: empty choices in response")
	}
	return result.Choices[0].Message.Content, nil
}
