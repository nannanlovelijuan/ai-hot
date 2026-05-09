import 'package:flutter/material.dart';
import 'package:ai_hot/theme/colors.dart';

/// 单条更新日志记录。
class ChangelogEntry {
  final String date;
  final String time;
  final String type;
  final String description;

  const ChangelogEntry({
    required this.date,
    required this.time,
    required this.type,
    required this.description,
  });
}

/// 更新日志页面，时间线布局展示各版本变更。
class ChangelogPage extends StatelessWidget {
  const ChangelogPage({super.key});

  static const _entries = [
    ChangelogEntry(
      date: '2026-05-09',
      time: '00:00',
      type: 'launch',
      description: 'AI HOT 正式上线，支持 AI 内容聚合、评分精选、每日日报',
    ),
    ChangelogEntry(
      date: '2026-05-09',
      time: '10:00',
      type: 'feature',
      description: '新增 RSS 订阅支持，可通过 /feed 端点订阅全站内容',
    ),
    ChangelogEntry(
      date: '2026-05-09',
      time: '14:00',
      type: 'feature',
      description: '新增 Agent 接入页面，提供系统 Prompt、Feed 地址和 REST API 文档',
    ),
    ChangelogEntry(
      date: '2026-05-09',
      time: '16:00',
      type: 'fix',
      description: '修复日报页面在移动端侧边栏不显示的问题',
    ),
  ];

  @override
  Widget build(BuildContext context) {
    return ListView.builder(
      padding: const EdgeInsets.all(24),
      itemCount: _entries.length,
      itemBuilder: (context, index) {
        return _TimelineItem(entry: _entries[index], isLast: index == _entries.length - 1);
      },
    );
  }
}

class _TimelineItem extends StatelessWidget {
  final ChangelogEntry entry;
  final bool isLast;

  const _TimelineItem({required this.entry, required this.isLast});

  Color _badgeColor(String type) => switch (type) {
        'launch' => AppColors.scoreGreen,
        'feature' => const Color(0xFF3B82F6),
        'fix' => AppColors.scoreOrange,
        _ => AppColors.scoreGray,
      };

  String _badgeLabel(String type) => switch (type) {
        'launch' => '上线',
        'feature' => '新功能',
        'fix' => '修复',
        _ => type,
      };

  @override
  Widget build(BuildContext context) {
    final color = _badgeColor(entry.type);
    return IntrinsicHeight(
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          SizedBox(
            width: 80,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.end,
              children: [
                Text(entry.date, style: const TextStyle(fontSize: 11, color: Colors.grey)),
                Text(entry.time, style: const TextStyle(fontSize: 12, fontWeight: FontWeight.w500)),
              ],
            ),
          ),
          const SizedBox(width: 16),
          Column(
            children: [
              Container(
                width: 12,
                height: 12,
                decoration: BoxDecoration(color: color, shape: BoxShape.circle),
              ),
              if (!isLast)
                Expanded(child: Container(width: 2, color: Colors.grey.withValues(alpha: 0.3))),
            ],
          ),
          const SizedBox(width: 16),
          Expanded(
            child: Padding(
              padding: const EdgeInsets.only(bottom: 24),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Container(
                    padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
                    decoration: BoxDecoration(
                      color: color.withValues(alpha: 0.15),
                      borderRadius: BorderRadius.circular(4),
                      border: Border.all(color: color.withValues(alpha: 0.5)),
                    ),
                    child: Text(
                      _badgeLabel(entry.type),
                      style: TextStyle(fontSize: 11, color: color, fontWeight: FontWeight.w600),
                    ),
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Text(entry.description, style: const TextStyle(fontSize: 14, height: 1.5)),
                  ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }
}
