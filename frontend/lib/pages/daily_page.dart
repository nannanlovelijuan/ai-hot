import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:ai_hot/models/daily_model.dart';
import 'package:ai_hot/providers/daily_provider.dart';
import 'package:ai_hot/widgets/daily/daily_section_card.dart';
import 'package:ai_hot/widgets/daily/history_sidebar.dart';

/// 日报页面：宽屏显示历史侧边栏 + 内容区，窄屏顶部显示日期选择器。
class DailyPage extends StatefulWidget {
  final String? date;

  const DailyPage({super.key, this.date});

  @override
  State<DailyPage> createState() => _DailyPageState();
}

class _DailyPageState extends State<DailyPage> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!mounted) return;
      final provider = context.read<DailyProvider>();
      if (widget.date != null) {
        provider.loadByDate(widget.date!);
      } else {
        provider.loadCurrent();
      }
      provider.loadHistory();
    });
  }

  @override
  Widget build(BuildContext context) {
    return Consumer<DailyProvider>(
      builder: (context, provider, child) {
        return LayoutBuilder(
          builder: (context, constraints) {
            if (constraints.maxWidth >= 680) {
              return Row(
                children: [
                  SizedBox(
                    width: 220,
                    child: HistorySidebar(
                      groupedHistory: provider.groupedHistory,
                      selectedDate: provider.selectedDate,
                      onDateSelected: provider.selectDate,
                    ),
                  ),
                  const VerticalDivider(width: 1),
                  Expanded(
                    child: _DailyContent(
                      isLoading: provider.isLoading,
                      error: provider.error,
                      report: provider.current,
                    ),
                  ),
                ],
              );
            }
            return Column(
              children: [
                if (provider.history.isNotEmpty)
                  _DateChipRow(
                    history: provider.history,
                    selectedDate: provider.selectedDate,
                    onDateSelected: provider.selectDate,
                  ),
                Expanded(
                  child: _DailyContent(
                    isLoading: provider.isLoading,
                    error: provider.error,
                    report: provider.current,
                  ),
                ),
              ],
            );
          },
        );
      },
    );
  }
}

class _DailyContent extends StatelessWidget {
  final bool isLoading;
  final String? error;
  final DailyReport? report;

  const _DailyContent({required this.isLoading, this.error, this.report});

  @override
  Widget build(BuildContext context) {
    if (isLoading) return const Center(child: CircularProgressIndicator());
    if (error != null) return Center(child: Text('加载失败：$error'));
    if (report == null) return const Center(child: Text('暂无日报'));

    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        Text(
          '${report!.date} AI 热点日报',
          style: Theme.of(context).textTheme.titleLarge?.copyWith(fontWeight: FontWeight.bold),
        ),
        const SizedBox(height: 16),
        ...report!.sections.map((s) => DailySectionCard(section: s)),
      ],
    );
  }
}

class _DateChipRow extends StatelessWidget {
  final List<DailySummary> history;
  final String? selectedDate;
  final ValueChanged<String> onDateSelected;

  const _DateChipRow({
    required this.history,
    required this.selectedDate,
    required this.onDateSelected,
  });

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      height: 44,
      child: ListView.separated(
        scrollDirection: Axis.horizontal,
        padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 4),
        itemCount: history.length,
        separatorBuilder: (context, i) => const SizedBox(width: 8),
        itemBuilder: (context, i) {
          final s = history[i];
          return FilterChip(
            label: Text(s.date, style: const TextStyle(fontSize: 12)),
            selected: s.date == selectedDate,
            onSelected: (_) => onDateSelected(s.date),
            materialTapTargetSize: MaterialTapTargetSize.shrinkWrap,
          );
        },
      ),
    );
  }
}
