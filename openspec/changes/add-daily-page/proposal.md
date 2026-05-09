# add-daily-page：日报页面

## 背景

AI HOT 每天生成一份 AI 动态日报，按分类分 section 展示精选条目。日报页需要支持查看最新日报、按日期导航历史日报，桌面端用左侧侧边栏，移动端用下拉日期选择器。

## 目标

- 实现日报详情内容区：section 序号 + 分类名 + 条目数，每条 h3 标题 + 来源 badge + 摘要 + 原文链接
- 实现历史侧边栏（桌面）：按月 ExpansionTile 分组，每天日期 + 当日头条截断，当前日期高亮
- 实现移动端顶部下拉日期选择器
- 路由：`/daily`（最新）和 `/daily/:date`（指定日期）

## 非目标

- 不实现日报生成逻辑（属于 add-ai-pipeline）
- 开发阶段使用 fixture JSON 模拟 API 响应

## 影响范围

- 新增 `frontend/lib/pages/daily_page.dart`
- 新增 `frontend/lib/widgets/daily/`（section_card.dart、history_sidebar.dart、date_selector.dart）
- 新增 `frontend/lib/providers/daily_provider.dart`
- 新增 `frontend/lib/api/daily_api.dart`

## 成功标准

- `/daily` 显示最新日报，内容按 section 分组
- `/daily/2026-05-01` 显示指定日期日报
- 桌面端左侧侧边栏按月折叠展示历史，当前日期高亮
- 移动端顶部下拉可切换日期，列表更新
- 日报不存在时显示"暂无日报"提示，不崩溃
