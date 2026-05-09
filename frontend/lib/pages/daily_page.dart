import 'package:flutter/material.dart';

/// 日报页面占位，接受可选日期参数，Wave 2 实现时直接替换此文件内容。
class DailyPage extends StatelessWidget {
  final String? date;

  const DailyPage({super.key, this.date});

  @override
  Widget build(BuildContext context) {
    final label = date != null ? '日报（$date）- 待实现' : '日报 - 待实现';
    return Center(child: Text(label));
  }
}
