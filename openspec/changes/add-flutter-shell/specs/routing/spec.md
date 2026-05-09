# 路由框架 规格变更

## ADDED Requirements

### Requirement: go_router ShellRoute

系统 SHALL 使用 go_router 的 `ShellRoute` 包裹所有页面，确保 `AppShell`（侧边栏/导航栏）在页面切换时不重建。

#### Scenario: 导航时 AppShell 不重建

- GIVEN 当前页面为 `/`
- WHEN 导航到 `/daily`
- THEN AppShell 的状态（如侧边栏滚动位置）保持不变，不触发 initState

### Requirement: 全部页面路由注册

系统 SHALL 注册以下路由（页面内容为占位 Widget）：`/`、`/all`、`/daily`、`/daily/:date`、`/agent`、`/about`、`/changelog`、`/feedback`。

#### Scenario: 深链直接访问

- GIVEN Flutter Web 部署完成
- WHEN 浏览器直接访问 `https://example.com/daily/2026-05-09`
- THEN 应用正确渲染，显示对应路由的占位内容，不跳转 404

### Requirement: 404 处理

系统 SHALL 配置 go_router `errorBuilder`，未匹配路由时显示 404 提示页面，而非崩溃。

#### Scenario: 未知路由

- GIVEN 用户访问 `/unknown-path`
- WHEN go_router 无法匹配
- THEN 显示"页面不存在"提示，提供返回首页链接，无 FlutterError
