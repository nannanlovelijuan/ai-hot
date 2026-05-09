// Package ai 实现内容处理管线中的各 AI 调用步骤。
package ai

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	pkgai "github.com/yourusername/ai-hot/backend/packages/ai"
)

const summaryPromptTpl = `你是一名 AI 行业分析师，请为以下文章生成 100-150 字的中文摘要。
要求：保留关键数字、模型名、公司名；不加主观评价；直接输出摘要正文，无需标题或引导语。
文章标题：%s
文章内容：%s`

// GenerateSummary 使用 provider 为给定文章生成 100-150 字中文摘要。
// 若返回超过 150 字则截断到最后一个句号位置。
func GenerateSummary(ctx context.Context, provider pkgai.Provider, title, content string) (string, error) {
	truncated := truncateContent(content, 2000)
	prompt := fmt.Sprintf(summaryPromptTpl, title, truncated)
	messages := []pkgai.Message{
		{Role: "user", Content: prompt},
	}
	result, err := provider.Chat(ctx, messages)
	if err != nil {
		return "", fmt.Errorf("summary chat: %w", err)
	}
	result = strings.TrimSpace(result)
	return truncateToSentence(result, 150), nil
}

// truncateContent 按字符数截断内容。
func truncateContent(s string, maxChars int) string {
	count := 0
	for i := range s {
		if count >= maxChars {
			return s[:i]
		}
		count++
	}
	return s
}

// truncateToSentence 若字符数超过 max，截断到最后一个句号位置。
func truncateToSentence(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	// 找最后一个句号（中英文）
	runes := []rune(s)
	cutAt := max
	for i := max - 1; i >= 0; i-- {
		if runes[i] == '。' || runes[i] == '.' || runes[i] == '！' || runes[i] == '？' {
			cutAt = i + 1
			break
		}
	}
	return string(runes[:cutAt])
}
