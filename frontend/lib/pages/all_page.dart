import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:ai_hot/providers/items_provider.dart';
import 'package:ai_hot/widgets/timeline/timeline_card.dart';
import 'package:ai_hot/widgets/timeline/timeline_day.dart';
import 'package:ai_hot/models/item_model.dart';

/// 全部动态页：双层筛选 + 翻页器。
class AllPage extends StatefulWidget {
  const AllPage({super.key});

  @override
  State<AllPage> createState() => _AllPageState();
}

class _AllPageState extends State<AllPage> {
  String? _sourceType;
  String? _category;
  int _page = 1;
  // 游标栈：_pageCursors[i] 是加载第 i+1 页所需的游标，首页始终为 null。
  final List<String?> _pageCursors = [null];

  static const _sourceTypes = [
    (label: '全部来源', value: null),
    (label: 'RSS', value: 'RSS'),
    (label: 'Web', value: 'WEB'),
  ];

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
      context.read<ItemsProvider>().loadFirst(mode: 'all', category: _category);
    });
  }

  void _reload() {
    setState(() {
      _page = 1;
      _pageCursors
        ..clear()
        ..add(null);
    });
    context.read<ItemsProvider>().loadFirst(
          mode: 'all',
          category: _category,
          sourceType: _sourceType,
        );
  }

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        // 信源类型筛选
        Padding(
          padding: const EdgeInsets.fromLTRB(16, 12, 16, 0),
          child: SingleChildScrollView(
            scrollDirection: Axis.horizontal,
            child: Row(
              children: _sourceTypes.map((st) {
                return Padding(
                  padding: const EdgeInsets.only(right: 8),
                  child: FilterChip(
                    label: Text(st.label),
                    selected: _sourceType == st.value,
                    onSelected: (_) {
                      setState(() => _sourceType = st.value);
                      _reload();
                    },
                  ),
                );
              }).toList(),
            ),
          ),
        ),
        // 分类筛选
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 4),
          child: SingleChildScrollView(
            scrollDirection: Axis.horizontal,
            child: Row(
              children: _categories.map((cat) {
                return Padding(
                  padding: const EdgeInsets.only(right: 8),
                  child: FilterChip(
                    label: Text(cat.label),
                    selected: _category == cat.value,
                    onSelected: (_) {
                      setState(() => _category = cat.value);
                      _reload();
                    },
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
              return _AllList(items: provider.items);
            },
          ),
        ),
        // 翻页器
        Consumer<ItemsProvider>(
          builder: (context, provider, child) => _Paginator(
            page: _page,
            hasMore: provider.hasMore,
            onPrev: _page > 1
                ? () {
                    setState(() => _page--);
                    provider.loadFirst(
                      mode: 'all',
                      category: _category,
                      sourceType: _sourceType,
                      cursor: _pageCursors[_page - 1],
                    );
                  }
                : null,
            onNext: provider.hasMore
                ? () {
                    final nextCursor = provider.nextCursor;
                    setState(() {
                      _page++;
                      if (_page > _pageCursors.length) {
                        _pageCursors.add(nextCursor);
                      }
                    });
                    provider.loadFirst(
                      mode: 'all',
                      category: _category,
                      sourceType: _sourceType,
                      cursor: _pageCursors[_page - 1],
                    );
                  }
                : null,
          ),
        ),
      ],
    );
  }
}

class _AllList extends StatelessWidget {
  final List<ItemModel> items;

  const _AllList({required this.items});

  @override
  Widget build(BuildContext context) {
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

    return ListView(
      padding: const EdgeInsets.all(16),
      children: widgets,
    );
  }
}

class _Paginator extends StatelessWidget {
  final int page;
  final bool hasMore;
  final VoidCallback? onPrev;
  final VoidCallback? onNext;

  const _Paginator({
    required this.page,
    required this.hasMore,
    this.onPrev,
    this.onNext,
  });

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 8),
      child: Row(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          IconButton(
            icon: const Icon(Icons.chevron_left),
            onPressed: onPrev,
            tooltip: '上一页',
          ),
          Text('第 $page 页', style: const TextStyle(fontSize: 14)),
          IconButton(
            icon: const Icon(Icons.chevron_right),
            onPressed: onNext,
            tooltip: '下一页',
          ),
        ],
      ),
    );
  }
}
