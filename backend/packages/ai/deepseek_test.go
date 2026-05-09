package ai

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func newDeepSeekTestProvider(srv *httptest.Server) *DeepSeekProvider {
	return &DeepSeekProvider{
		apiKey:   "test-key",
		model:    "deepseek-chat",
		client:   srv.Client(),
		endpoint: srv.URL,
	}
}

func TestDeepSeekChat_Normal(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"hello"}}]}`))
	}))
	defer srv.Close()

	p := newDeepSeekTestProvider(srv)
	resp, err := p.Chat(context.Background(), []Message{{Role: "user", Content: "hi"}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp != "hello" {
		t.Fatalf("expected 'hello', got %q", resp)
	}
}

func TestDeepSeekChat_429(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "5")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	p := newDeepSeekTestProvider(srv)
	_, err := p.Chat(context.Background(), []Message{{Role: "user", Content: "hi"}})
	if err == nil {
		t.Fatal("expected error for 429, got nil")
	}
	var pe *ProviderError
	if !errors.As(err, &pe) {
		t.Fatalf("expected *ProviderError, got %T: %v", err, err)
	}
	if pe.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("expected StatusCode 429, got %d", pe.StatusCode)
	}
	if pe.RetryAfter != 5*time.Second {
		t.Fatalf("expected RetryAfter 5s, got %v", pe.RetryAfter)
	}
}

func TestDeepSeekChat_Timeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 阻塞 500ms，确保客户端 ctx 超时（100ms）先触发，handler 随后正常返回以便 server 能关闭
		time.Sleep(500 * time.Millisecond)
	}))
	defer srv.Close()

	// 使用 DeepSeekProvider 默认的 30 秒 HTTP client，但通过 ctx 注入 100ms 超时
	p := &DeepSeekProvider{
		apiKey:   "test-key",
		model:    "deepseek-chat",
		client:   srv.Client(),
		endpoint: srv.URL,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	_, err := p.Chat(ctx, []Message{{Role: "user", Content: "hi"}})
	if err == nil {
		t.Fatal("expected timeout error, got nil")
	}
	errStr := err.Error()
	if !strings.Contains(errStr, "deadline exceeded") &&
		!strings.Contains(errStr, "context deadline exceeded") &&
		!strings.Contains(errStr, "context canceled") {
		t.Fatalf("expected timeout/deadline error, got: %v", err)
	}
}

func TestDeepSeekChatJSON_InvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"not json at all"}}]}`))
	}))
	defer srv.Close()

	p := newDeepSeekTestProvider(srv)
	_, err := p.ChatJSON(context.Background(), []Message{{Role: "user", Content: "hi"}}, `{"type":"object"}`)
	if err == nil {
		t.Fatal("expected error for invalid JSON response, got nil")
	}
	if !strings.Contains(err.Error(), "invalid JSON response") {
		t.Fatalf("expected 'invalid JSON response' error, got: %v", err)
	}
}
