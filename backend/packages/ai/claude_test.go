package ai

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newClaudeTestProvider(srv *httptest.Server) *ClaudeProvider {
	return &ClaudeProvider{
		apiKey:   "test-key",
		model:    "claude-3-5-sonnet-20241022",
		client:   srv.Client(),
		endpoint: srv.URL,
	}
}

func TestClaudeChat_Normal(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 验证必要请求头
		if r.Header.Get("x-api-key") == "" {
			t.Error("missing x-api-key header")
		}
		if r.Header.Get("anthropic-version") != "2023-06-01" {
			t.Errorf("unexpected anthropic-version: %s", r.Header.Get("anthropic-version"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"world"}]}`))
	}))
	defer srv.Close()

	p := newClaudeTestProvider(srv)
	resp, err := p.Chat(context.Background(), []Message{{Role: "user", Content: "hello"}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp != "world" {
		t.Fatalf("expected 'world', got %q", resp)
	}
}

func TestClaudeChat_SystemMessage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"ok"}]}`))
	}))
	defer srv.Close()

	p := newClaudeTestProvider(srv)
	msgs := []Message{
		{Role: "system", Content: "you are helpful"},
		{Role: "user", Content: "hello"},
	}
	resp, err := p.Chat(context.Background(), msgs)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp != "ok" {
		t.Fatalf("expected 'ok', got %q", resp)
	}
}
