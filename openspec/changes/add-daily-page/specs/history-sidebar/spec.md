# 历史侧边栏 规格变更

## ADDED Requirements

### Requirement: 按月分组展示

系统 SHALL 在历史侧边栏中按月将历史日报分组，每月为一个 ExpansionTile，展开后列出该月每天的记录。

#### Scenario: 多月分组

- GIVEN 历史日报跨越 2026年4月和5月
- WHEN 渲染侧边栏
- THEN 显示"2026年5月"和"2026年4月"两个 ExpansionTile，当前月默认展开

### Requirement: 每日条目显示

系统 SHALL 在每月展开列表中每天显示：日期数字（如"09"）+ 当日头条标题（一行截断，overflow ellipsis）。

#### Scenario: 长标题截断

- GIVEN 某日头条标题超过侧边栏宽度
- WHEN 渲染该日条目
- THEN 标题在一行内以 "..." 截断，不换行

### Requirement: 当前日期高亮

系统 SHALL 将当前正在查看的日期对应条目显示为高亮状态（使用 ListTile `selected: true`）。

#### Scenario: 高亮更新

- GIVEN 当前查看日期为 2026-05-09
- WHEN 渲染侧边栏
- THEN 2026-05-09 对应的 ListTile selected=true，视觉上有高亮色

#### Scenario: 切换日期后高亮跟随

- GIVEN 用户从 2026-05-09 切换到 2026-05-08
- WHEN 侧边栏更新
- THEN 2026-05-08 高亮，2026-05-09 取消高亮

### Requirement: 点击日期切换内容

系统 SHALL 在点击侧边栏中的日期条目后，更新右侧内容区为对应日期的日报，同时更新 URL 为 `/daily/:date`。

#### Scenario: 侧边栏点击跳转

- GIVEN 当前查看最新日报 `/daily`
- WHEN 点击侧边栏 2026-05-08
- THEN 右侧内容更新为 2026-05-08 日报，URL 变为 `/daily/2026-05-08`

### Requirement: 移动端日期下拉选择器

系统 SHALL 在移动端（< 768px）用 DropdownButton 替代侧边栏，选项为全部历史日期，选择后更新内容区。

#### Scenario: 下拉选择日期

- GIVEN 移动端，当前查看最新日报
- WHEN 展开下拉选择 2026-05-07
- THEN 内容区更新为 2026-05-07 日报
