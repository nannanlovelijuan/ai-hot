import 'package:flutter/material.dart';

/// 全局颜色 Token，暗色/亮色模式各一套，避免硬编码散落在页面文件中。
class AppColors {
  static const Color backgroundDark = Color(0xFF060814);
  static const Color backgroundLight = Color(0xFFF8F9FA);
  static const Color scoreGreen = Color(0xFF22C55E);
  static const Color scoreOrange = Color(0xFFF97316);
  static const Color scoreGray = Color(0xFF9CA3AF);

  // surface 系列（dark 模式）
  static const Color surfaceDark = Color(0xFF0D1117);
  static const Color surfaceLight = Color(0xFFFFFFFF);

  // divider
  static const Color dividerDark = Color(0xFF21262D);
  static const Color dividerLight = Color(0xFFE5E7EB);

  // text 系列
  static const Color textPrimaryDark = Color(0xFFF0F6FC);
  static const Color textSecondaryDark = Color(0xFF8B949E);
  static const Color textPrimaryLight = Color(0xFF111827);
  static const Color textSecondaryLight = Color(0xFF6B7280);

  /// 根据分数返回对应颜色：>=80 绿，60-79 橙，<60 灰。
  static Color forScore(int score) {
    if (score >= 80) return scoreGreen;
    if (score >= 60) return scoreOrange;
    return scoreGray;
  }
}
