import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:provider/provider.dart';
import 'package:ai_hot/providers/theme_provider.dart';

/// 桌面侧边导航栏，同时作为移动端 Drawer 的内容使用。
class SideNav extends StatelessWidget {
  const SideNav({super.key});

  static const _navItems = [
    (label: '精选', path: '/', icon: Icons.star_outline),
    (label: '全部', path: '/all', icon: Icons.grid_view),
    (label: '日报', path: '/daily', icon: Icons.newspaper_outlined),
  ];

  @override
  Widget build(BuildContext context) {
    final location = GoRouterState.of(context).uri.path;

    return Column(
      children: [
        const SizedBox(height: 24),
        Expanded(
          child: ListView(
            padding: EdgeInsets.zero,
            children: _navItems.map((item) {
              final isSelected = item.path == '/'
                  ? location == '/'
                  : location.startsWith(item.path);
              return ListTile(
                leading: Icon(item.icon),
                title: Text(item.label),
                selected: isSelected,
                onTap: () => context.go(item.path),
              );
            }).toList(),
          ),
        ),
        // 主题切换按钮：dark → light → system → dark 循环
        _ThemeToggleButton(),
        const SizedBox(height: 16),
      ],
    );
  }
}

class _ThemeToggleButton extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    final themeProvider = context.watch<ThemeProvider>();
    final (icon, tooltip, nextMode) = switch (themeProvider.mode) {
      ThemeMode.dark => (Icons.dark_mode, '切换为亮色', ThemeMode.light),
      ThemeMode.light => (Icons.light_mode, '切换为系统', ThemeMode.system),
      ThemeMode.system => (Icons.brightness_auto, '切换为暗色', ThemeMode.dark),
    };

    return IconButton(
      icon: Icon(icon),
      tooltip: tooltip,
      onPressed: () => themeProvider.setMode(nextMode),
    );
  }
}
