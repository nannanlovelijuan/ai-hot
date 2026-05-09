# add-static-pages：静态功能页面

## 背景

AI HOT 除内容展示外，还需要 About（介绍作者/项目）、Changelog（版本历史）、Agent 接入文档（供 AI Agent 调用 API 的说明）和 Feedback（匿名反馈表单）四个辅助页面。内容基本静态，不依赖后端数据（Feedback 表单除外）。

## 目标

- 实现 About 页 `/about`：Hero + 项目介绍 + 联系方式二维码卡片
- 实现 Changelog 页 `/changelog`：时间线展示（日期 + 类型 badge + 描述），内容硬编码
- 实现 Agent 接入页 `/agent`：Tab（Skill / RSS / REST API）+ 参数说明表 + 可复制代码块
- 实现 Feedback 页 `/feedback`：匿名表单（内容 + 可选联系方式），提交到 `POST /api/feedback`

## 非目标

- 不实现后台的 Feedback 存储（属于 integration-ops 决定存储方式）
- Changelog 内容由开发者手动维护，不自动从 git log 生成

## 影响范围

- 新增 `frontend/lib/pages/about_page.dart`
- 新增 `frontend/lib/pages/changelog_page.dart`
- 新增 `frontend/lib/pages/agent_page.dart`
- 新增 `frontend/lib/pages/feedback_page.dart`
- 新增 `frontend/lib/widgets/code_block.dart`（可复制代码块组件）

## 成功标准

- 四个页面均可通过路由访问，无运行时错误
- Changelog 时间线至少渲染 3 条硬编码记录
- Agent 页 Tab 切换正常，代码块点击复制按钮后剪贴板有内容
- Feedback 表单提交后显示成功提示，网络错误时显示错误提示
