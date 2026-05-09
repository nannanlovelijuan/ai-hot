package ai

import (
	"context"
	"encoding/json"
	"fmt"

	pkgai "github.com/yourusername/ai-hot/backend/packages/ai"
)

// ScoreResult 是评分+分类+标签的结果。
type ScoreResult struct {
	Score    int      `json:"score"`
	Category string   `json:"category"`
	Tags     []string `json:"tags"`
}

var validCategories = map[string]bool{
	"ai-models":   true,
	"ai-products": true,
	"industry":    true,
	"paper":       true,
	"tip":         true,
}

const scoringSchema = `{"type":"object","properties":{"score":{"type":"integer","minimum":0,"maximum":100},"category":{"type":"string","enum":["ai-models","ai-products","industry","paper","tip"]},"tags":{"type":"array","items":{"type":"string"}}},"required":["score","category","tags"]}`

const scoringPromptTpl = `请对以下 AI 领域文章进行评分、分类和标签提取，以 JSON 格式输出。
评分维度：信息量（0-30）+ 新颖性（0-30）+ 对 AI 从业者的相关性（0-40），总分 0-100。
分类枚举：ai-models（模型相关）、ai-products（AI 产品/工具）、industry（行业动态）、paper（学术论文）、tip（实用技巧）。
文章标题：%s
文章内容：%s`

// ScoreAndClassify 使用单次 ChatJSON 调用返回评分、分类和标签。
// 若 Category 不在枚举范围内则返回 error。
func ScoreAndClassify(ctx context.Context, provider pkgai.Provider, title, content string) (ScoreResult, error) {
	truncated := truncateContent(content, 2000)
	prompt := fmt.Sprintf(scoringPromptTpl, title, truncated)
	messages := []pkgai.Message{
		{Role: "user", Content: prompt},
	}
	raw, err := provider.ChatJSON(ctx, messages, scoringSchema)
	if err != nil {
		return ScoreResult{}, fmt.Errorf("scoring chatjson: %w", err)
	}
	var result ScoreResult
	if err := json.Unmarshal([]byte(raw), &result); err != nil {
		return ScoreResult{}, fmt.Errorf("scoring unmarshal: %w", err)
	}
	if !validCategories[result.Category] {
		return ScoreResult{}, fmt.Errorf("invalid category: %s", result.Category)
	}
	return result, nil
}
