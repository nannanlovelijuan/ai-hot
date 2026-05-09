# 应用布局 规格变更

## ADDED Requirements

### Requirement: 响应式断点切换

系统 SHALL 在 `AppShell` 中使用 `LayoutBuilder` 监听宽度，宽度 >= 768px 时显示桌面布局（左侧 220px 固定侧边栏 + 右侧 flex:1 内容区），宽度 < 768px 时显示移动布局（顶部 AppBar + 底部 NavigationBar + Drawer）。

#### Scenario: 桌面布局阈值

- GIVEN 设备/窗口宽度为 768px
- WHEN 渲染 AppShell
- THEN 侧边栏可见，底部 NavigationBar 不可见

#### Scenario: 移动布局阈值

- GIVEN 设备/窗口宽度为 767px
- WHEN 渲染 AppShell
- THEN 底部 NavigationBar 可见，侧边栏不可见

### Requirement: 侧边栏导航项

系统 SHALL 在桌面端侧边栏中显示以下导航项（图标 + 标签）：精选（/）、全部（/all）、日报（/daily），以及底部的设置（主题切换）。

#### Scenario: 导航项点击跳转

- GIVEN 当前页面为 `/`
- WHEN 点击侧边栏"日报"导航项
- THEN 当前路由变为 `/daily`，内容区更新

### Requirement: 移动端 Drawer

系统 SHALL 在移动端提供与桌面侧边栏内容相同的 Drawer，通过 AppBar 汉堡菜单打开。

#### Scenario: Drawer 打开

- GIVEN 移动端布局
- WHEN 点击 AppBar 左侧汉堡菜单图标
- THEN Drawer 从左侧滑出，显示导航项

### Requirement: 无布局溢出

系统 SHALL 保证 AppShell 在 320px 到 1920px 任意宽度下不产生 RenderFlex overflow 错误。

#### Scenario: 极小屏幕无溢出

- GIVEN 窗口宽度为 320px
- WHEN 渲染 AppShell（含占位页面内容）
- THEN Flutter inspector 无黄色溢出警告条
