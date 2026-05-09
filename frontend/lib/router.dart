import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:ai_hot/widgets/app_shell.dart';
import 'package:ai_hot/pages/selected_page.dart';
import 'package:ai_hot/pages/all_page.dart';
import 'package:ai_hot/pages/daily_page.dart';
import 'package:ai_hot/pages/agent_page.dart';
import 'package:ai_hot/pages/about_page.dart';
import 'package:ai_hot/pages/changelog_page.dart';
import 'package:ai_hot/pages/feedback_page.dart';

/// 全局路由配置，使用 ShellRoute 将所有页面嵌套在 AppShell 响应式布局中。
final appRouter = GoRouter(
  routes: [
    ShellRoute(
      builder: (context, state, child) => AppShell(child: child),
      routes: [
        GoRoute(path: '/', builder: (c, s) => const SelectedPage()),
        GoRoute(path: '/all', builder: (c, s) => const AllPage()),
        GoRoute(path: '/daily', builder: (c, s) => const DailyPage()),
        GoRoute(
          path: '/daily/:date',
          builder: (c, s) => DailyPage(date: s.pathParameters['date']),
        ),
        GoRoute(path: '/agent', builder: (c, s) => const AgentPage()),
        GoRoute(path: '/about', builder: (c, s) => const AboutPage()),
        GoRoute(path: '/changelog', builder: (c, s) => const ChangelogPage()),
        GoRoute(path: '/feedback', builder: (c, s) => const FeedbackPage()),
      ],
    ),
  ],
  errorBuilder: (context, state) => Scaffold(
    body: Center(
      child: Column(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          const Text('404', style: TextStyle(fontSize: 48)),
          const SizedBox(height: 16),
          Text('页面不存在：${state.uri}'),
          const SizedBox(height: 24),
          TextButton(
            onPressed: () => context.go('/'),
            child: const Text('返回首页'),
          ),
        ],
      ),
    ),
  ),
);
