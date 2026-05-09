package ai

import "fmt"

// injectJSONSchema 在消息列表中注入 JSON Schema 约束。
// 若存在 system message，追加到其 Content；否则在首位插入一条 system message。
func injectJSONSchema(messages []Message, schema string) []Message {
	instruction := fmt.Sprintf("请以 JSON 格式回复，符合以下 schema：%s", schema)

	result := make([]Message, 0, len(messages)+1)
	injected := false
	for _, m := range messages {
		if m.Role == "system" && !injected {
			result = append(result, Message{
				Role:    "system",
				Content: m.Content + "\n" + instruction,
			})
			injected = true
			continue
		}
		result = append(result, m)
	}
	if !injected {
		result = append([]Message{{Role: "system", Content: instruction}}, result...)
	}
	return result
}
