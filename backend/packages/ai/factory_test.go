package ai

import (
	"strings"
	"testing"
)

func TestFactory_KnownProviders(t *testing.T) {
	cases := []struct {
		name         string
		expectedType interface{}
	}{
		{"deepseek", (*DeepSeekProvider)(nil)},
		{"DeepSeek", (*DeepSeekProvider)(nil)},
		{"DEEPSEEK", (*DeepSeekProvider)(nil)},
		{"claude", (*ClaudeProvider)(nil)},
		{"Claude", (*ClaudeProvider)(nil)},
		{"openai", (*OpenAIProvider)(nil)},
		{"OpenAI", (*OpenAIProvider)(nil)},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, err := New(tc.name, "key", "model")
			if err != nil {
				t.Fatalf("New(%q) returned unexpected error: %v", tc.name, err)
			}
			if p == nil {
				t.Fatalf("New(%q) returned nil provider", tc.name)
			}
		})
	}
}

func TestFactory_DeepSeekType(t *testing.T) {
	p, err := New("deepseek", "key", "model")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := p.(*DeepSeekProvider); !ok {
		t.Fatalf("expected *DeepSeekProvider, got %T", p)
	}
}

func TestFactory_UnknownProvider(t *testing.T) {
	_, err := New("unknown", "", "")
	if err == nil {
		t.Fatal("expected error for unknown provider, got nil")
	}
	if !strings.Contains(err.Error(), "unknown provider") {
		t.Fatalf("expected 'unknown provider' in error, got: %v", err)
	}
}
