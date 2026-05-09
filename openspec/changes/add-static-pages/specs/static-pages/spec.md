# 静态功能页面 规格变更

## ADDED Requirements

### Requirement: About 页面

系统 SHALL 实现 `/about` 页面，包含 Hero 区域（标题 + 标语）、项目介绍文字、联系方式二维码卡片（微信 + 飞书）。

#### Scenario: About 页面渲染

- GIVEN 访问 `/about`
- WHEN 页面加载
- THEN 显示项目名称、介绍文字和联系方式卡片，无运行时错误

#### Scenario: 二维码图片加载失败

- GIVEN 二维码图片 URL 无法访问
- WHEN 渲染二维码卡片
- THEN 显示占位图标，页面布局不损坏

### Requirement: Changelog 页面

系统 SHALL 实现 `/changelog` 页面，以时间线形式展示硬编码的版本更新记录，至少包含 3 条记录，每条显示日期、时间、类型 badge（launch/feature/fix/improvement）和描述。

#### Scenario: Changelog 渲染

- GIVEN 访问 `/changelog`
- WHEN 页面加载
- THEN 显示时间线，至少 3 条记录，每条有类型 badge 和描述文字

#### Scenario: 类型 badge 颜色区分

- GIVEN Changelog 有 launch 和 fix 两种类型条目
- WHEN 渲染
- THEN 两种类型的 badge 颜色不同

### Requirement: Agent 接入页面

系统 SHALL 实现 `/agent` 页面，包含 Skill / RSS / REST 三个 Tab，REST Tab 下有 API 参数说明表和可复制的 curl 代码块。

#### Scenario: Tab 切换

- GIVEN 访问 `/agent`，默认显示 Skill Tab
- WHEN 点击 RSS Tab
- THEN 显示 3 个 Feed 端点地址和使用说明，Skill 内容隐藏

#### Scenario: 代码块复制

- GIVEN REST Tab 中的 curl 示例代码块
- WHEN 点击复制按钮
- THEN 剪贴板内容为代码块完整文本，显示 SnackBar "已复制"

### Requirement: Feedback 页面

系统 SHALL 实现 `/feedback` 页面，包含内容输入框（必填，最多 500 字）和联系方式输入框（选填），提交调用 `POST /api/feedback`。

#### Scenario: 空内容不提交

- GIVEN Feedback 页面，内容输入框为空
- WHEN 点击提交按钮
- THEN 显示表单校验错误"内容不能为空"，不发起 API 请求

#### Scenario: 提交成功提示

- GIVEN 内容已填写，API 返回 200
- WHEN 点击提交
- THEN 显示 SnackBar "感谢反馈！"，表单内容清空

#### Scenario: 提交失败提示

- GIVEN API 返回 500 或网络超时
- WHEN 提交失败
- THEN 显示 SnackBar "提交失败，请稍后重试"，表单内容保留

#### Scenario: 字数限制

- GIVEN 内容输入超过 500 字
- WHEN 继续输入
- THEN 超出部分被截断，显示当前字数 / 500 计数器
