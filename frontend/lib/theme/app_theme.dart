import 'package:flutter/material.dart';
import 'package:ai_hot/theme/colors.dart';

/// 提供暗色/亮色两套完整 ThemeData，统一排版与颜色规范。
class AppTheme {
  static ThemeData dark() => ThemeData(
        brightness: Brightness.dark,
        scaffoldBackgroundColor: AppColors.backgroundDark,
        colorScheme: const ColorScheme.dark(
          surface: AppColors.surfaceDark,
          primary: AppColors.scoreGreen,
        ),
        textTheme: const TextTheme(
          titleMedium: TextStyle(fontSize: 16, fontWeight: FontWeight.w500),
          bodyMedium: TextStyle(fontSize: 14),
          bodySmall: TextStyle(fontSize: 12),
        ),
        dividerColor: AppColors.dividerDark,
      );

  static ThemeData light() => ThemeData(
        brightness: Brightness.light,
        scaffoldBackgroundColor: AppColors.backgroundLight,
        colorScheme: const ColorScheme.light(
          surface: AppColors.surfaceLight,
          primary: AppColors.scoreGreen,
        ),
        textTheme: const TextTheme(
          titleMedium: TextStyle(fontSize: 16, fontWeight: FontWeight.w500),
          bodyMedium: TextStyle(fontSize: 14),
          bodySmall: TextStyle(fontSize: 12),
        ),
        dividerColor: AppColors.dividerLight,
      );
}
