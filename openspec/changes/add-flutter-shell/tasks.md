# 实现任务

## 1. 设计系统

- [ ] 1.1 创建 `frontend/lib/theme/colors.dart`，定义 `AppColors` 类（const 静态字段）：backgroundDark=#060814、backgroundLight=#F8F9FA、scoreGreen=#22C55E、scoreOrange=#F97316、scoreGray=#9CA3AF，及 surface、divider、text 系列色；实现 `static Color forScore(int score)` 方法（>=80 绿，60-79 橙，<60 灰）
  - 涉及文件：`frontend/lib/theme/colors.dart`（新建）
  - 覆盖需求：`design-system: 颜色 Token`
  - 验证：`AppColors.forScore(80)` 返回 `AppColors.scoreGreen`；`AppColors.forScore(60)` 返回 `AppColors.scoreOrange`；`AppColors.forScore(59)` 返回 `AppColors.scoreGray`（Widget test 验证）

- [ ] 1.2 创建 `frontend/lib/theme/app_theme.dart`，实现 `AppTheme.dark()` 和 `AppTheme.light()` 两个 `ThemeData` 工厂方法：dark 主题 scaffoldBackgroundColor=#060814；textTheme 定义 titleMedium(16sp)、bodyMedium(14sp)、bodySmall(12sp)
  - 涉及文件：`frontend/lib/theme/app_theme.dart`（新建）
  - 覆盖需求：`design-system: 主题数据`、`design-system: 字体和间距规范`
  - 验证：Widget test：`AppTheme.dark().scaffoldBackgroundColor == const Color(0xFF060814)` 为 true；`AppTheme.dark().textTheme.titleMedium?.fontSize == 16` 为 true

## 2. 主题系统

- [ ] 2.1 创建 `frontend/lib/providers/theme_provider.dart`，实现 `ThemeProvider extends ChangeNotifier`：字段 `_mode` 默认 `ThemeMode.dark`；`setMode(ThemeMode)` 更新 `_mode` + 调用 `notifyListeners()` + 写 SharedPreferences（key: `theme_mode`，值为 mode.name）；`loadFromPrefs()` 读取并恢复，无记录时保持 dark
  - 涉及文件：`frontend/lib/providers/theme_provider.dart`（新建）
  - 覆盖需求：`theme-system: 三态主题切换`、`theme-system: 主题持久化`
  - 验证：Widget test：`setMode(ThemeMode.light)` 后 `provider.mode == ThemeMode.light`；mock SharedPreferences 无 `theme_mode` 时 `loadFromPrefs()` 后 mode 为 dark

## 3. 路由框架

- [ ] 3.1 替换 `frontend/lib/router.dart`，使用 go_router `ShellRoute` 包裹 `AppShell`，注册全部 8 个路由：`/`、`/all`、`/daily`、`/daily/:date`、`/agent`、`/about`、`/changelog`、`/feedback`；配置 `errorBuilder` 返回 404 提示页面
  - 涉及文件：`frontend/lib/router.dart`（修改）
  - 覆盖需求：`routing: go_router ShellRoute`、`routing: 全部页面路由注册`、`routing: 404 处理`
  - 验证：`flutter analyze` 零错误；Widget test：navigate 到 `/daily/2026-05-09` 后 router.state.path 正确；访问 `/unknown` 渲染 errorBuilder 返回的 Widget

- [ ] 3.2 创建各页面占位文件（每个 `pages/` 下的 `.dart` 文件返回 `Center(child: Text('<页面名> - 待实现'))`），文件路径固定，Wave 2 worktree 直接替换内容：selected_page.dart、all_page.dart、daily_page.dart、agent_page.dart、about_page.dart、changelog_page.dart、feedback_page.dart
  - 涉及文件：`frontend/lib/pages/selected_page.dart` 等 7 个文件（新建）
  - 覆盖需求：`routing: 全部页面路由注册`
  - 验证：`flutter analyze` 零错误；router 中引用的所有 builder 都能正常 import

## 4. AppShell 响应式布局

- [ ] 4.1 创建 `frontend/lib/widgets/app_shell.dart`，实现 `AppShell`：使用 `LayoutBuilder` 判断宽度，>= 768px 显示桌面布局（`Row`：220px 固定 `SideNav` + `Expanded(child: child)`），< 768px 显示移动布局（`Scaffold`：AppBar + body + NavigationBar + Drawer）
  - 涉及文件：`frontend/lib/widgets/app_shell.dart`（新建）
  - 覆盖需求：`app-layout: 响应式断点切换`、`app-layout: 无布局溢出`
  - 验证：Widget test（`MediaQuery` 宽度=768）：SideNav 可见，NavigationBar 不可见；（宽度=767）：反之；（宽度=320）：无 `RenderFlex overflow`

- [ ] 4.2 创建 `frontend/lib/widgets/side_nav.dart`，实现桌面端 `SideNav`：包含精选（`/`）、全部（`/all`）、日报（`/daily`）三个导航项（图标+标签），底部显示主题切换按钮；点击项目调用 `context.go(path)`
  - 涉及文件：`frontend/lib/widgets/side_nav.dart`（新建）
  - 覆盖需求：`app-layout: 侧边栏导航项`
  - 验证：Widget test：点击"日报"后 GoRouter location 变为 `/daily`

- [ ] 4.3 在 `AppShell` 移动端布局中配置 `Drawer`（内容与 SideNav 相同）和 `NavigationBar`（3 个 destination：精选、全部、日报）；AppBar 显示当前页面标题和汉堡菜单图标
  - 涉及文件：`frontend/lib/widgets/app_shell.dart`（修改）
  - 覆盖需求：`app-layout: 侧边栏导航项`、`app-layout: 移动端 Drawer`
  - 验证：Widget test（宽度=375）：点击汉堡菜单图标后 Drawer 打开（`find.byType(Drawer)` 存在）

## 5. 主 App 入口

- [ ] 5.1 修改 `frontend/lib/main.dart`：初始化 `SharedPreferences`、创建 `ThemeProvider` 并调用 `loadFromPrefs()`、使用 `MultiProvider` 注入 ThemeProvider、使用 `MaterialApp.router` 配合 router 和 ThemeProvider 的 themeMode
  - 涉及文件：`frontend/lib/main.dart`（修改）
  - 覆盖需求：`theme-system: 三态主题切换`、`routing: go_router ShellRoute`
  - 验证：`flutter run -d chrome` 无运行时错误；浏览器直接访问 `/daily/2026-05-09` 显示占位内容（不 404）

## 6. 最终验证

- [ ] 6.1 执行全套静态分析和 Widget 测试
  - 涉及文件：无需修改
  - 覆盖需求：所有 specs 成功标准
  - 验证：`cd frontend && flutter analyze` 零 error；`flutter test` 全部通过；手动测试：拖动浏览器宽度穿越 768px 断点，布局正确切换；主题切换后刷新页面主题保持
