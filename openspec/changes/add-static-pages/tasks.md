# 实现任务

## 1. 公共组件

- [ ] 1.1 创建 `frontend/lib/widgets/code_block.dart`，实现 `CodeBlock`：接受 `code: String` 和 `language: String` 参数；使用 `SelectableText` 显示代码（monospace 字体，深色背景 Container，圆角）；右上角 `IconButton(Icons.copy)` 点击后调用 `Clipboard.setData` 并显示 `SnackBar("已复制")`
  - 涉及文件：`frontend/lib/widgets/code_block.dart`（新建）
  - 覆盖需求：`static-pages: Agent 接入页面`（代码块复制）
  - 验证：Widget test（mock Clipboard）：点击复制按钮后 `Clipboard.setData` 被调用，SnackBar 文字为"已复制"

## 2. About 页面

- [ ] 2.1 替换 `frontend/lib/pages/about_page.dart` 为完整实现：Hero 区域（项目名 + 标语，深色背景，居中布局）；项目介绍段落；联系方式卡片 Row（微信二维码图片 + 飞书二维码图片，`CachedNetworkImage`，加载失败时显示占位图标）
  - 涉及文件：`frontend/lib/pages/about_page.dart`（修改）
  - 覆盖需求：`static-pages: About 页面`
  - 验证：Widget test：二维码图片 URL 为空/错误时页面布局无损坏（无 overflow，无 FlutterError）；访问 `/about` 路由无运行时错误

## 3. Changelog 页面

- [ ] 3.1 在 `frontend/lib/pages/changelog_page.dart` 中定义 `ChangelogEntry` 类（date、time、type、description 字段），硬编码至少 3 条记录（type 含 launch、feature、fix 中至少 2 种）；实现时间线布局（竖线 + 圆点 + `Row`：左侧日期时间 + 类型 badge + 描述）；不同 type badge 颜色不同
  - 涉及文件：`frontend/lib/pages/changelog_page.dart`（修改）
  - 覆盖需求：`static-pages: Changelog 页面`
  - 验证：Widget test：渲染后 `ChangelogEntry` 数量 >= 3；launch 和 fix 类型 badge 背景色不同；访问 `/changelog` 无运行时错误

## 4. Agent 接入页面

- [ ] 4.1 替换 `frontend/lib/pages/agent_page.dart` 为完整实现：`DefaultTabController`（3 个 Tab：Skill / RSS / REST）+ `TabBarView`；Skill Tab：系统 Prompt 模板文字；RSS Tab：3 个 Feed 端点地址（/feed、/feed/all、/feed/daily）+ 使用说明；REST Tab：API 参数表（Table Widget）+ `CodeBlock` 显示 curl 示例
  - 涉及文件：`frontend/lib/pages/agent_page.dart`（修改）
  - 覆盖需求：`static-pages: Agent 接入页面`
  - 验证：Widget test：点击 RSS Tab 后 Skill 内容不可见、Feed 端点地址可见；点击 REST Tab 中的 CodeBlock 复制按钮后 SnackBar 显示"已复制"；访问 `/agent` 无运行时错误

## 5. Feedback 页面

- [ ] 5.1 创建 `frontend/lib/api/feedback_api.dart`，定义 `FeedbackApi` 接口和 `RealFeedbackApi` 实现：`submit(content: String, contact: String?)` 发起 `POST /api/feedback`，超时 10 秒，成功返回 void，失败抛出异常
  - 涉及文件：`frontend/lib/api/feedback_api.dart`（新建）
  - 覆盖需求：`static-pages: Feedback 页面`（提交 API）
  - 验证：`flutter analyze` 零错误

- [ ] 5.2 替换 `frontend/lib/pages/feedback_page.dart` 为完整实现：`Form`（GlobalKey）+ content `TextFormField`（必填，validator: 空时返回"内容不能为空"，maxLength: 500，显示字数计数器）+ contact `TextFormField`（选填）+ 提交按钮（提交时 setState disabled 防重复）；提交成功时 `SnackBar("感谢反馈！")` + 清空表单；提交失败时 `SnackBar("提交失败，请稍后重试")`，表单内容保留
  - 涉及文件：`frontend/lib/pages/feedback_page.dart`（修改）
  - 覆盖需求：`static-pages: Feedback 页面`
  - 验证：Widget test（mock FeedbackApi）：content 为空点击提交后显示"内容不能为空"校验错误，API 不被调用；mock API 成功后 SnackBar 文字"感谢反馈！"；mock API 失败后 SnackBar 文字"提交失败，请稍后重试"，content 文字保留；输入超 500 字后被截断

## 6. 最终验证

- [ ] 6.1 全量 Widget 测试和路由验收
  - 涉及文件：无需修改
  - 覆盖需求：所有 specs 成功标准
  - 验证：`cd frontend && flutter test` 全部通过；手动访问四个页面路由均无 FlutterError；CodeBlock 复制功能在 Chrome 中正常工作（受剪贴板权限影响，需要 HTTPS 或 localhost）
