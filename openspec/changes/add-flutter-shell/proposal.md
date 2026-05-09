# add-flutter-shell：Flutter 前端应用壳

## 背景

AI HOT 前端使用 Flutter 实现 Web / iOS / Android 三端统一交付。在功能页面开发前，需要先建立设计系统、响应式 AppShell、主题切换系统和路由框架，作为 add-feed-pages / add-daily-page / add-static-pages 三个 worktree 的共享基础。

## 目标

- 建立颜色 Token、字体、间距、圆角等设计系统
- 实现响应式 AppShell：桌面（>=768px）左侧 220px 固定侧边栏，移动端顶部 AppBar + 底部 NavigationBar + Drawer
- 实现 ThemeProvider：dark / light / system 三态，SharedPreferences 持久化
- 实现 go_router 路由框架（ShellRoute 包裹 AppShell），含全部页面占位

## 非目标

- 不实现任何业务页面的具体内容（页面只有占位 Widget）
- 不实现 API 调用
- 不实现状态管理业务逻辑

## 影响范围

- 新增 `frontend/lib/theme/`
- 新增 `frontend/lib/widgets/app_shell.dart` 及子组件
- 新增 `frontend/lib/router.dart`
- 新增 `frontend/lib/providers/theme_provider.dart`
- 新增各页面占位文件 `frontend/lib/pages/`

## 成功标准

- `flutter run -d chrome` 可以正常加载，无运行时错误
- 拖动浏览器宽度到 767px 时侧边栏隐藏，底部 NavigationBar 出现
- 主题切换按钮可以在 dark / light / system 之间循环，重启后保持
- 直接访问 `/daily/2026-05-09` URL 不报 404，显示占位内容
