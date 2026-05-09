package ai

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newOpenAITestProvider(srv *httptest.Server) *OpenAIProvider {
	return &OpenAIProvider{
		apiKey:   "test-key",
		model:    "gpt-4o",
		client:   srv.Client(),
		endpoint: srv.URL,
	}
}

func TestOpenAIChat_Normal(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 验证 Authorization header
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			t.Errorf("unexpected Authorization header: %s", auth)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"openai response"}}]}`))
	}))
	defer srv.Close()

	p := newOpenAITestProvider(srv)
	resp, err := p.Chat(context.Background(), []Message{{Role: "user", Content: "hi"}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp != "openai response" {
		t.Fatalf("expected 'openai response', got %q", resp)
	}
}
