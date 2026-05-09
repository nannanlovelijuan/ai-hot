// Package notifier 实现对外推送通知（飞书 Webhook 等）。
package notifier

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/yourusername/ai-hot/backend/internal/model"
)

// FeishuNotifier 通过飞书自定义机器人 Webhook 发送日报卡片。
type FeishuNotifier struct {
	webhookURL string
	siteURL    string
	client     *http.Client
}

// NewFeishuNotifier 构造 FeishuNotifier。siteURL 用于生成日报跳转链接。
func NewFeishuNotifier(webhookURL, siteURL string) *FeishuNotifier {
	return &FeishuNotifier{
		webhookURL: webhookURL,
		siteURL:    strings.TrimRight(siteURL, "/"),
		client:     &http.Client{Timeout: 10 * time.Second},
	}
}

// dailyContent 是解析 daily.Content JSON 所用的最小结构。
type dailyContent struct {
	Sections []struct {
		Title  string `json:"title"`
		Digest string `json:"digest"`
		Items  []struct {
			Title string `json:"title"`
			URL   string `json:"url"`
		} `json:"items"`
	} `json:"sections"`
}

// SendDailyReport 构建飞书交互式卡片并推送到 Webhook。
func (n *FeishuNotifier) SendDailyReport(daily *model.Daily) error {
	var content dailyContent
	if err := json.Unmarshal(daily.Content, &content); err != nil {
		return fmt.Errorf("解析日报内容: %w", err)
	}

	var sb strings.Builder
	for _, sec := range content.Sections {
		sb.WriteString(fmt.Sprintf("**%s**\n", sec.Title))
		if sec.Digest != "" {
			sb.WriteString(sec.Digest + "\n")
		}
		for i, it := range sec.Items {
			if i >= 3 {
				break
			}
			sb.WriteString(fmt.Sprintf("• [%s](%s)\n", it.Title, it.URL))
		}
		sb.WriteString("\n")
	}

	reportURL := fmt.Sprintf("%s/daily/%s", n.siteURL, daily.Date)
	card := map[string]any{
		"msg_type": "interactive",
		"card": map[string]any{
			"config": map[string]any{"wide_screen_mode": true},
			"header": map[string]any{
				"title":    map[string]any{"tag": "plain_text", "content": daily.Date + " AI 热点日报"},
				"template": "blue",
			},
			"elements": []any{
				map[string]any{
					"tag":  "div",
					"text": map[string]any{"tag": "lark_md", "content": sb.String()},
				},
				map[string]any{
					"tag": "action",
					"actions": []any{
						map[string]any{
							"tag":  "button",
							"text": map[string]any{"tag": "plain_text", "content": "查看完整日报"},
							"url":  reportURL,
							"type": "primary",
						},
					},
				},
			},
		},
	}

	body, err := json.Marshal(card)
	if err != nil {
		return fmt.Errorf("序列化飞书卡片: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.webhookURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("构建飞书请求: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := n.client.Do(req)
	if err != nil {
		return fmt.Errorf("发送飞书 Webhook: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("飞书 Webhook 返回非 200: %d", resp.StatusCode)
	}
	return nil
}
