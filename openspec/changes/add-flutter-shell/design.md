# add-flutter-shell：设计文档

## 推荐方案

ThemeProvider（ChangeNotifier）+ go_router（ShellRoute）+ 响应式 AppShell（LayoutBuilder 断点切换）。设计 Token 全部集中在 `lib/theme/` 目录，不散落在页面文件中。

## 关键取舍

| 设计点 | 选择 | 理由 |
|---|---|---|
| 状态管理 | Provider（ChangeNotifier） | 轻量，ThemeProvider 是唯一跨页共享状态；页面级状态用局部 StatefulWidget |
| 路由 | go_router + ShellRoute | Web 端语义化 URL；深链（/daily/2026-05-09）正确渲染 AppShell |
| 响应式断点 | 768px（对齐 PLAN.md） | LayoutBuilder 而非 MediaQuery，避免 context 层级问题 |
| 主题持久化 | SharedPreferences | 轻量，无需引入数据库；key: `theme_mode`，值: `dark`/`light`/`system` |

## 设计系统 Token

```dart
// lib/theme/colors.dart
class AppColors {
  static const backgroundDark  = Color(0xFF060814);
  static const backgroundLight = Color(0xFFF8F9FA);
  static const scoreGreen      = Color(0xFF22C55E); // score >= 80
  static const scoreOrange     = Color(0xFFF97316); // score 60-79
  static const scoreGray       = Color(0xFF9CA3AF); // score < 60
  // ... surface, divider, text 等
}
```

```dart
// lib/theme/app_theme.dart
class AppTheme {
  static ThemeData dark()  → ThemeData
  static ThemeData light() → ThemeData
}
```

## AppShell 响应式布局

```mermaid
flowchart TD
    Root[MaterialApp] --> ShellRoute
    ShellRoute --> AppShell
    AppShell --> LB[LayoutBuilder]
    LB --> |width >= 768| Desktop[Row: SideNav 220px + content flex:1]
    LB --> |width < 768| Mobile[Scaffold: AppBar + body + NavigationBar]
    Desktop --> SideNav[SideNav\n导航项 + 主题切换]
    Desktop --> Content[child 页面]
    Mobile --> Drawer[Drawer\n展开版 SideNav]
```

## 路由配置

```dart
// lib/router.dart
final router = GoRouter(routes: [
  ShellRoute(
    builder: (ctx, state, child) => AppShell(child: child),
    routes: [
      GoRoute(path: '/',          builder: → SelectedPagePlaceholder),
      GoRoute(path: '/all',       builder: → AllPagePlaceholder),
      GoRoute(path: '/daily',     builder: → DailyPagePlaceholder),
      GoRoute(path: '/daily/:date', builder: → DailyPagePlaceholder),
      GoRoute(path: '/agent',     builder: → AgentPagePlaceholder),
      GoRoute(path: '/about',     builder: → AboutPagePlaceholder),
      GoRoute(path: '/changelog', builder: → ChangelogPagePlaceholder),
      GoRoute(path: '/feedback',  builder: → FeedbackPagePlaceholder),
    ],
  ),
]);
```

## ThemeProvider

```dart
class ThemeProvider extends ChangeNotifier {
  ThemeMode _mode = ThemeMode.dark; // 默认深色

  ThemeMode get mode => _mode;

  Future<void> setMode(ThemeMode mode) async {
    _mode = mode;
    notifyListeners();
    await prefs.setString('theme_mode', mode.name);
  }

  Future<void> loadFromPrefs() async { ... }
}
```

## 依赖包版本

```yaml
dependencies:
  go_router: ^14.0.0
  provider: ^6.1.0
  shared_preferences: ^2.2.0
  dio: ^5.4.0
  cached_network_image: ^3.3.0
  intl: ^0.19.0
```

## 占位页面规范

每个占位 Widget 返回：

```dart
class SelectedPagePlaceholder extends StatelessWidget {
  @override
  Widget build(BuildContext context) =>
    const Center(child: Text('精选页 - 待实现'));
}
```

占位文件由本 change 创建，后续 Wave 2 worktree 直接替换内容，不改文件路径（避免冲突）。

## 错误处理

- go_router 未匹配路径：配置 `errorBuilder` 返回 404 页面
- SharedPreferences 读取异常：回退 ThemeMode.dark，不崩溃

## 测试策略

- Widget test：AppShell 在 767px 宽度显示 NavigationBar，768px 显示 SideNav
- Widget test：ThemeProvider setMode → MaterialApp.themeMode 更新
- `flutter analyze` 零 error
- Web 端：`flutter run -d chrome`，直接访问 `/daily/2026-05-09` 不报 404

## 兼容性

新建项目，无兼容性要求。
