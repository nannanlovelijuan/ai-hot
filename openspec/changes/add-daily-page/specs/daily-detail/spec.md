# 日报详情 规格变更

## ADDED Requirements

### Requirement: 最新日报加载

系统 SHALL 在访问 `/daily` 时自动加载最新一期日报（调用 `GET /api/public/daily`）。

#### Scenario: 最新日报显示

- GIVEN `/api/public/daily` 返回 2026-05-09 的日报
- WHEN 访问 `/daily`
- THEN 页面显示 "2026年5月9日 AI HOT 日报" 标题，sections 按顺序渲染

### Requirement: 指定日期日报加载

系统 SHALL 在访问 `/daily/:date` 时加载指定日期日报，date 参数传给 `GET /api/public/daily/:date`。

#### Scenario: 指定日期正确加载

- GIVEN `/api/public/daily/2026-05-08` 返回对应日报
- WHEN 访问 `/daily/2026-05-08`
- THEN 页面内容为 2026-05-08 日报

#### Scenario: 日期不存在时显示空状态

- GIVEN `/api/public/daily/2026-01-01` 返回 404
- WHEN 访问 `/daily/2026-01-01`
- THEN 显示"该日期暂无日报"提示和返回最新日报的链接

### Requirement: Section 渲染

系统 SHALL 按 sections 数组顺序渲染，每个 section 显示：序号（如"①"）+ 分类名 + 条目数（如"AI 模型 · 3条"），section 内每条显示 h3 标题 + 来源 badge + 摘要文本 + 原文链接。

#### Scenario: Section 条目数显示

- GIVEN section items 数组长度为 5
- WHEN 渲染 SectionCard
- THEN section header 显示"· 5条"

#### Scenario: 原文链接跳转

- GIVEN DailySectionItem 有 url 字段
- WHEN 点击"查看原文 →"
- THEN 调用 launchUrl 在浏览器打开

### Requirement: 响应式布局

系统 SHALL 在桌面端（>= 768px）显示左侧 200px 历史侧边栏 + 右侧内容，移动端显示顶部下拉选择器 + 全屏内容。

#### Scenario: 桌面端侧边栏

- GIVEN 窗口宽度 1200px
- WHEN 渲染日报页
- THEN 左侧历史侧边栏可见，宽度约 200px，右侧内容区正常渲染

#### Scenario: 移动端无侧边栏

- GIVEN 窗口宽度 375px
- WHEN 渲染日报页
- THEN 无侧边栏，顶部显示日期下拉选择器
