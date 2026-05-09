import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:ai_hot/api/daily_api.dart';
import 'package:ai_hot/providers/theme_provider.dart';
import 'package:ai_hot/providers/daily_provider.dart';
import 'package:ai_hot/router.dart';
import 'package:ai_hot/theme/app_theme.dart';

const _useFixtures = bool.fromEnvironment('USE_FIXTURES');

void main() async {
  WidgetsFlutterBinding.ensureInitialized();
  await SharedPreferences.getInstance();
  final themeProvider = ThemeProvider();
  await themeProvider.loadFromPrefs();

  final DailyApi dailyApi = _useFixtures
      ? FixtureDailyApi()
      : RealDailyApi(Dio(BaseOptions(baseUrl: const String.fromEnvironment('API_BASE', defaultValue: ''))));

  runApp(
    MultiProvider(
      providers: [
        ChangeNotifierProvider.value(value: themeProvider),
        ChangeNotifierProvider(create: (_) => DailyProvider(dailyApi)),
      ],
      child: const AiHotApp(),
    ),
  );
}

/// 应用根 Widget，订阅 ThemeProvider 驱动主题切换。
class AiHotApp extends StatelessWidget {
  const AiHotApp({super.key});

  @override
  Widget build(BuildContext context) {
    final themeProvider = context.watch<ThemeProvider>();
    return MaterialApp.router(
      title: 'AI HOT',
      theme: AppTheme.light(),
      darkTheme: AppTheme.dark(),
      themeMode: themeProvider.mode,
      routerConfig: appRouter,
    );
  }
}
