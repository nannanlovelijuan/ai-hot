package ai

import (
	"context"
	"fmt"
	"strings"

	pkgai "github.com/yourusername/ai-hot/backend/packages/ai"
)

const reasonPromptTpl = `用 50 字以内的中文，说明这篇文章为什么值得 AI 从业者关注。不重复标题，直接输出理由，无需引导语。
文章标题：%s
文章摘要：%s`

// GenerateReason 为精选条目生成 50 字内的推荐理由。
func GenerateReason(ctx context.Context, provider pkgai.Provider, title, summary string) (string, error) {
	prompt := fmt.Sprintf(reasonPromptTpl, title, summary)
	messages := []pkgai.Message{
		{Role: "user", Content: prompt},
	}
	result, err := provider.Chat(ctx, messages)
	if err != nil {
		return "", fmt.Errorf("reason chat: %w", err)
	}
	return strings.TrimSpace(result), nil
}
