import 'dart:async';
import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:ai_hot/providers/items_provider.dart';
import 'package:ai_hot/widgets/timeline/timeline_card.dart';
import 'package:ai_hot/widgets/timeline/timeline_day.dart';
import 'package:ai_hot/models/item_model.dart';

/// 精选页：带分类 Tab 和搜索框的无限滚动 Timeline。
class SelectedPage extends StatefulWidget {
  const SelectedPage({super.key});

  @override
  State<SelectedPage> createState() => _SelectedPageState();
}

class _SelectedPageState extends State<SelectedPage> {
  final _scrollCtrl = ScrollController();
  final _searchCtrl = TextEditingController();
  Timer? _debounce;
  String? _category;

  static const _categories = [
    (label: '全部', value: null),
    (label: '模型', value: 'ai-models'),
    (label: '产品', value: 'ai-products'),
    (label: '行业', value: 'industry'),
    (label: '论文', value: 'paper'),
    (label: '技巧', value: 'tip'),
  ];

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      context.read<ItemsProvider>().loadFirst(mode: 'selected', category: _category);
    });
    _scrollCtrl.addListener(_onScroll);
  }

  @override
  void dispose() {
    _scrollCtrl.dispose();
    _searchCtrl.dispose();
    _debounce?.cancel();
    super.dispose();
  }

  void _onScroll() {
    if (_scrollCtrl.position.pixels >= _scrollCtrl.position.maxScrollExtent - 200) {
      context.read<ItemsProvider>().loadMore(mode: 'selected', category: _category, q: _searchCtrl.text);
    }
  }

  void _onSearchChanged(String value) {
    _debounce?.cancel();
    _debounce = Timer(const Duration(milliseconds: 500), () {
      if (!mounted) return;
      context.read<ItemsProvider>().loadFirst(mode: 'selected', category: _category, q: value);
    });
  }

  void _onCategoryChanged(String? cat) {
    setState(() => _category = cat);
    context.read<ItemsProvider>().loadFirst(mode: 'selected', category: cat, q: _searchCtrl.text);
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        // 搜索框
        Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 16, 0),
          child: TextField(
            controller: _searchCtrl,
            onChanged: _onSearchChanged,
            decoration: InputDecoration(
              hintText: '搜索内容...',
              prefixIcon: const Icon(Icons.search),
              border: OutlineInputBorder(borderRadius: BorderRadius.circular(8)),
              contentPadding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
              isDense: true,
            ),
          ),
        ),
        // 分类 Tab
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 8),
          child: SingleChildScrollView(
            scrollDirection: Axis.horizontal,
            child: Row(
              children: _categories.map((cat) {
                final selected = _category == cat.value;
                return Padding(
                  padding: const EdgeInsets.only(right: 8),
                  child: FilterChip(
                    label: Text(cat.label),
                    selected: selected,
                    onSelected: (_) => _onCategoryChanged(cat.value),
                  ),
                );
              }).toList(),
            ),
          ),
        ),
        // 内容列表
        Expanded(
          child: Consumer<ItemsProvider>(
            builder: (context, provider, child) {
              if (provider.isLoading && provider.items.isEmpty) {
                return const Center(child: CircularProgressIndicator());
              }
              if (provider.items.isEmpty) {
                return const Center(child: Text('暂无内容'));
              }
              return _TimelineList(
                items: provider.items,
                scrollCtrl: _scrollCtrl,
                isLoading: provider.isLoading,
              );
            },
          ),
        ),
      ],
    );
  }
}

class _TimelineList extends StatelessWidget {
  final List<ItemModel> items;
  final ScrollController scrollCtrl;
  final bool isLoading;

  const _TimelineList({required this.items, required this.scrollCtrl, required this.isLoading});

  @override
  Widget build(BuildContext context) {
    // 按天分组
    final groups = <DateTime, List<ItemModel>>{};
    for (final item in items) {
      final day = DateTime(item.publishedAt.year, item.publishedAt.month, item.publishedAt.day);
      (groups[day] ??= []).add(item);
    }
    final sortedDays = groups.keys.toList()..sort((a, b) => b.compareTo(a));

    final widgets = <Widget>[];
    for (final day in sortedDays) {
      widgets.add(TimelineDayHeader(date: day));
      for (final item in groups[day]!) {
        widgets.add(TimelineCard(item: item));
      }
    }
    if (isLoading) {
      widgets.add(const Padding(
        padding: EdgeInsets.all(16),
        child: Center(child: CircularProgressIndicator()),
      ));
    }

    return ListView(
      controller: scrollCtrl,
      padding: const EdgeInsets.all(16),
      children: widgets,
    );
  }
}
