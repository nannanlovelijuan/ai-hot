# 主题系统 规格变更

## ADDED Requirements

### Requirement: 三态主题切换

系统 SHALL 实现 `ThemeProvider`，支持 dark / light / system 三种模式，通过 `setMode(ThemeMode)` 方法切换。

#### Scenario: 切换到浅色主题

- GIVEN 当前主题为 dark
- WHEN 调用 `provider.setMode(ThemeMode.light)`
- THEN `MaterialApp.themeMode` 变为 `ThemeMode.light`，页面背景色变为浅色

#### Scenario: system 模式跟随系统

- GIVEN 系统偏好为深色模式
- WHEN 主题模式设为 system
- THEN 应用显示深色主题

### Requirement: 主题持久化

系统 SHALL 通过 `SharedPreferences` 持久化主题选择，key 为 `theme_mode`，App 启动时读取并恢复。

#### Scenario: 持久化恢复

- GIVEN 用户设置主题为 light 并关闭 App
- WHEN 重新启动 App
- THEN `ThemeProvider.mode` 为 `ThemeMode.light`，不需要用户重新设置

#### Scenario: 首次启动默认深色

- GIVEN SharedPreferences 中无 `theme_mode` 记录（首次安装）
- WHEN 启动 App
- THEN `ThemeProvider.mode` 为 `ThemeMode.dark`
