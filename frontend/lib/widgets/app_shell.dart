import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:ai_hot/widgets/side_nav.dart';

/// 响应式布局壳层：>= 768px 显示侧边栏桌面布局，< 768px 显示含底部导航栏的移动端布局。
class AppShell extends StatelessWidget {
  final Widget child;

  const AppShell({super.key, required this.child});

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        if (constraints.maxWidth >= 768) {
          return Scaffold(
            body: Row(
              children: [
                const SizedBox(width: 220, child: SideNav()),
                const VerticalDivider(width: 1),
                Expanded(child: child),
              ],
            ),
          );
        } else {
          return _MobileShell(child: child);
        }
      },
    );
  }
}

class _MobileShell extends StatelessWidget {
  final Widget child;

  const _MobileShell({required this.child});

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: Text(_currentPageTitle(context)),
      ),
      drawer: const Drawer(child: SideNav()),
      body: child,
      bottomNavigationBar: NavigationBar(
        selectedIndex: _selectedIndex(context),
        onDestinationSelected: (i) {
          const paths = ['/', '/all', '/daily'];
          context.go(paths[i]);
        },
        destinations: const [
          NavigationDestination(icon: Icon(Icons.star_outline), label: '精选'),
          NavigationDestination(icon: Icon(Icons.grid_view), label: '全部'),
          NavigationDestination(
              icon: Icon(Icons.newspaper_outlined), label: '日报'),
        ],
      ),
    );
  }

  int _selectedIndex(BuildContext context) {
    final location = GoRouterState.of(context).uri.path;
    if (location.startsWith('/all')) return 1;
    if (location.startsWith('/daily')) return 2;
    return 0;
  }

  String _currentPageTitle(BuildContext context) {
    final location = GoRouterState.of(context).uri.path;
    if (location.startsWith('/all')) return '全部';
    if (location.startsWith('/daily')) return '日报';
    if (location == '/agent') return 'Agent';
    if (location == '/about') return '关于';
    if (location == '/changelog') return '更新日志';
    if (location == '/feedback') return '反馈';
    return '精选';
  }
}
