# 设计系统 规格变更

## ADDED Requirements

### Requirement: 颜色 Token

系统 SHALL 在 `frontend/lib/theme/colors.dart` 定义以下颜色常量：深色背景 `#060814`、浅色背景 `#F8F9FA`，以及 Score 颜色：绿 `#22C55E`（score>=80）、橙 `#F97316`（score 60-79）、灰 `#9CA3AF`（score<60）。

#### Scenario: Score 颜色映射

- GIVEN score = 85
- WHEN 调用 `AppColors.forScore(85)`
- THEN 返回 `AppColors.scoreGreen`（`Color(0xFF22C55E)`）

#### Scenario: Score 边界值

- GIVEN score = 60
- WHEN 调用 `AppColors.forScore(60)`
- THEN 返回 `AppColors.scoreOrange`

### Requirement: 主题数据

系统 SHALL 在 `frontend/lib/theme/app_theme.dart` 提供 `AppTheme.dark()` 和 `AppTheme.light()` 两个 `ThemeData` 工厂方法，深色主题使用 `#060814` 为 scaffold background color。

#### Scenario: 深色主题背景

- GIVEN 应用使用 AppTheme.dark()
- WHEN 读取 `theme.scaffoldBackgroundColor`
- THEN 值为 `Color(0xFF060814)`

### Requirement: 字体和间距规范

系统 SHALL 在主题中定义统一字体大小（title: 16sp，body: 14sp，caption: 12sp）和内容区域水平 padding（16px 移动端，24px 桌面端）。

#### Scenario: 规范在代码中可引用

- GIVEN `AppTheme` 已定义
- WHEN 在 Widget 中使用 `Theme.of(context).textTheme.titleMedium`
- THEN 返回 fontSize=16 的 TextStyle
