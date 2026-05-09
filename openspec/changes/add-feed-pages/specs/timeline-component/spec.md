# Timeline 组件 规格变更

## ADDED Requirements

### Requirement: 按天分组渲染

系统 SHALL 将 items 列表按 published_at 日期分组，每组显示一个 DayHeader（格式："5月9日"）后跟该天的条目列表。

#### Scenario: 多天分组

- GIVEN 10 条 items，5 条 published_at 为 5月9日，5 条为 5月8日
- WHEN 渲染 Timeline
- THEN 显示两个 DayHeader（"5月9日"和"5月8日"），各下方有 5 条 TimelineItem

### Requirement: TimelineRail 竖线圆点

系统 SHALL 在 TimelineItem 左侧显示竖线 + 圆点，表示时间轴轨道，相邻条目的竖线连续。

#### Scenario: 竖线连续性

- GIVEN 同一天有 3 条条目
- WHEN 渲染
- THEN 3 个 TimelineItem 的竖线视觉上连续，不间断

### Requirement: TimelineCard 结构

系统 SHALL 在 TimelineCard 中按顺序渲染：CardHead（头像 + 来源名 + handle + ScoreBadge）、标题（可点击链接）、摘要、MediaGrid（有图片时）、TagRow（有标签时）、ReasonRow（is_selected=true 时显示推荐理由）。

#### Scenario: 非精选不显示 ReasonRow

- GIVEN item.is_selected = false
- WHEN 渲染 TimelineCard
- THEN 无 ReasonRow Widget

#### Scenario: 无图片时不显示 MediaGrid

- GIVEN item.media_urls 为空数组
- WHEN 渲染 TimelineCard
- THEN 无 MediaGrid Widget

### Requirement: ScoreBadge 颜色

系统 SHALL 根据 score 值显示对应颜色的 ScoreBadge：>= 80 绿色，60-79 橙色，< 60 灰色。

#### Scenario: 高分绿色 badge

- GIVEN item.score = 80
- WHEN 渲染 ScoreBadge
- THEN badge 背景色为 `AppColors.scoreGreen`

### Requirement: MediaGrid 布局

系统 SHALL 按图片数量自适应布局：1 张全宽，2-4 张 2 列网格。

#### Scenario: 单图全宽

- GIVEN item.media_urls.length = 1
- WHEN 渲染 MediaGrid
- THEN 图片占满卡片宽度

#### Scenario: 2-4 图 2 列网格

- GIVEN item.media_urls.length = 3
- WHEN 渲染 MediaGrid
- THEN 显示 2 列，第一行 2 张，第二行 1 张（居左或居中）
