# 网页抓取器 规格变更

## ADDED Requirements

### Requirement: CSS 选择器提取

系统 SHALL 支持通过 `source.config.selector` 指定 CSS 选择器，使用 `goquery` 从静态 HTML 中提取内容。

#### Scenario: 静态 HTML 提取

- GIVEN mock HTTP server 返回 HTML，包含 `.article-title` 和 `.article-content` 元素
- AND source.config = `{"url": "...", "title_selector": ".article-title", "content_selector": ".article-content"}`
- WHEN 调用 `WebFetcher.Fetch(ctx, source)`
- THEN 返回的 RawItem 包含正确提取的 title 和 raw_content

### Requirement: chromedp 降级

系统 SHALL 在 goquery 提取内容为空时（JS 渲染页面），自动降级使用 chromedp 无头浏览器。

#### Scenario: JS 渲染页面降级

- GIVEN 目标页面内容由 JavaScript 动态渲染，静态 HTML 无目标元素
- WHEN 调用 `WebFetcher.Fetch(ctx, source)`
- THEN goquery 提取为空后自动调用 chromedp，最终返回包含内容的 RawItem

### Requirement: chromedp 超时限制

系统 SHALL 对 chromedp 调用设置 30 秒超时。

#### Scenario: chromedp 超时

- GIVEN 目标页面 30 秒内选择器未出现
- WHEN chromedp 等待选择器
- THEN 30 秒后返回 timeout error，记录到 source.last_error
