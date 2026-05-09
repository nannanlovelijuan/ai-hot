# add-ai-provider-sdk：AI 厂商抽象层

## 背景

AI HOT 的 AI 处理管线（摘要/评分/日报）需要调用大语言模型。为避免与单一厂商强绑定，需要一个统一接口，使得切换厂商只需修改环境变量，不改业务代码。

## 目标

- 定义 `AIProvider` 接口（Chat 方法 + JSON 结构化输出方法）
- 实现 DeepSeek、Claude（Anthropic）、OpenAI 三个厂商适配器
- 实现工厂方法，通过环境变量选择提供商和模型
- 覆盖单元测试（mock HTTP，不消耗真实 API）

## 非目标

- 不实现具体的摘要/评分业务 Prompt（属于 add-ai-pipeline）
- 不实现流式输出（当前业务不需要）
- 不支持多模态

## 影响范围

- 新增 `backend/packages/ai/` 全部文件
- 不改动其他任何目录

## 成功标准

- `go test ./packages/ai/...` 全部通过
- 切换 `AI_SUMMARY_PROVIDER=openai` 时工厂方法返回 OpenAI 适配器实例
- 不存在对任何厂商 SDK 的直接导入（全部通过接口隔离）
