import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:ai_hot/theme/colors.dart';
import 'package:ai_hot/theme/app_theme.dart';
import 'package:ai_hot/providers/theme_provider.dart';

void main() {
  group('AppColors.forScore', () {
    test('>=80 返回 scoreGreen', () {
      expect(AppColors.forScore(80), AppColors.scoreGreen);
      expect(AppColors.forScore(100), AppColors.scoreGreen);
    });

    test('60-79 返回 scoreOrange', () {
      expect(AppColors.forScore(60), AppColors.scoreOrange);
      expect(AppColors.forScore(79), AppColors.scoreOrange);
    });

    test('<60 返回 scoreGray', () {
      expect(AppColors.forScore(59), AppColors.scoreGray);
      expect(AppColors.forScore(0), AppColors.scoreGray);
    });
  });

  group('AppTheme', () {
    test('dark scaffoldBackgroundColor 为 #060814', () {
      expect(
        AppTheme.dark().scaffoldBackgroundColor,
        const Color(0xFF060814),
      );
    });

    test('dark textTheme.titleMedium fontSize 为 16', () {
      expect(AppTheme.dark().textTheme.titleMedium?.fontSize, 16);
    });
  });

  group('ThemeProvider', () {
    setUp(() {
      SharedPreferences.setMockInitialValues({});
    });

    test('默认模式为 dark', () {
      final provider = ThemeProvider();
      expect(provider.mode, ThemeMode.dark);
    });

    test('setMode 切换主题模式', () async {
      final provider = ThemeProvider();
      await provider.setMode(ThemeMode.light);
      expect(provider.mode, ThemeMode.light);
    });

    test('无持久化记录时 loadFromPrefs 保持 dark', () async {
      final provider = ThemeProvider();
      await provider.loadFromPrefs();
      expect(provider.mode, ThemeMode.dark);
    });

    test('有持久化记录时 loadFromPrefs 恢复主题', () async {
      SharedPreferences.setMockInitialValues({'theme_mode': 'light'});
      final provider = ThemeProvider();
      await provider.loadFromPrefs();
      expect(provider.mode, ThemeMode.light);
    });
  });
}
