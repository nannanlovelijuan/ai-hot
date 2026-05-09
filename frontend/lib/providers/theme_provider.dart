import 'package:flutter/material.dart';
import 'package:shared_preferences/shared_preferences.dart';

/// 管理全局主题模式，支持暗色/亮色/跟随系统三态，并持久化到 SharedPreferences。
class ThemeProvider extends ChangeNotifier {
  ThemeMode _mode = ThemeMode.dark;

  ThemeMode get mode => _mode;

  /// 切换主题并写入持久化存储。
  Future<void> setMode(ThemeMode mode) async {
    _mode = mode;
    notifyListeners();
    final prefs = await SharedPreferences.getInstance();
    await prefs.setString('theme_mode', mode.name);
  }

  /// 从持久化存储恢复上次主题，无记录时保持默认暗色。
  Future<void> loadFromPrefs() async {
    final prefs = await SharedPreferences.getInstance();
    final saved = prefs.getString('theme_mode');
    if (saved != null) {
      _mode = ThemeMode.values.firstWhere(
        (m) => m.name == saved,
        orElse: () => ThemeMode.dark,
      );
      notifyListeners();
    }
  }
}
