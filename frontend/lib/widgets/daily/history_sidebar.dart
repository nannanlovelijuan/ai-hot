import 'package:flutter/material.dart';
import 'package:ai_hot/models/daily_model.dart';

/// 历史日报侧边栏，按月分组展示。
class HistorySidebar extends StatelessWidget {
  final Map<String, List<DailySummary>> groupedHistory;
  final String? selectedDate;
  final ValueChanged<String> onDateSelected;

  const HistorySidebar({
    super.key,
    required this.groupedHistory,
    required this.selectedDate,
    required this.onDateSelected,
  });

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final months = groupedHistory.keys.toList();
    if (months.isEmpty) {
      return const Center(child: Text('暂无历史'));
    }
    return ListView.builder(
      padding: const EdgeInsets.symmetric(vertical: 8),
      itemCount: months.length,
      itemBuilder: (context, i) {
        final month = months[i];
        final entries = groupedHistory[month]!;
        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 8, 16, 4),
              child: Text(
                month,
                style: theme.textTheme.labelSmall?.copyWith(color: theme.colorScheme.outline),
              ),
            ),
            ...entries.map((s) => ListTile(
                  dense: true,
                  selected: s.date == selectedDate,
                  title: Text(
                    s.date,
                    style: const TextStyle(fontSize: 13, fontWeight: FontWeight.w600),
                  ),
                  subtitle: Text(
                    s.headline,
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    style: const TextStyle(fontSize: 12),
                  ),
                  onTap: () => onDateSelected(s.date),
                )),
          ],
        );
      },
    );
  }
}
