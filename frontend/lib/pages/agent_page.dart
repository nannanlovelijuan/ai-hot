import 'package:flutter/material.dart';
import 'package:ai_hot/widgets/code_block.dart';

/// Agent 接入页面，提供 Skill / RSS / REST 三种接入方式。
class AgentPage extends StatelessWidget {
  const AgentPage({super.key});

  static const _systemPrompt = '''你是一个 AI 行业信息助手，帮助用户了解最新 AI 动态。

在回答关于 AI 行业新闻、模型发布、产品更新的问题时，你可以通过以下 API 获取最新信息：
- 获取精选内容：GET /api/public/items?mode=selected
- 获取最新日报：GET /api/public/daily
- 搜索特定主题：GET /api/public/items?q=关键词

请基于最新数据为用户提供准确、客观的行业资讯。''';

  static const _curlExample = '''curl "https://api.aihot.dev/api/public/items?mode=selected&category=ai-models&take=10" \\
  -H "Accept: application/json"''';

  @override
  Widget build(BuildContext context) {
    return DefaultTabController(
      length: 3,
      child: Column(
        children: [
          const TabBar(
            tabs: [
              Tab(text: 'Skill'),
              Tab(text: 'RSS'),
              Tab(text: 'REST'),
            ],
          ),
          Expanded(
            child: TabBarView(
              children: [
                _SkillTab(systemPrompt: _systemPrompt),
                const _RssTab(),
                _RestTab(curlExample: _curlExample),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _SkillTab extends StatelessWidget {
  final String systemPrompt;

  const _SkillTab({required this.systemPrompt});

  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text('系统 Prompt 模板', style: Theme.of(context).textTheme.titleLarge),
          const SizedBox(height: 8),
          const Text('将以下 Prompt 作为 System Message 接入你的 AI Agent：', style: TextStyle(color: Colors.grey)),
          const SizedBox(height: 16),
          CodeBlock(code: systemPrompt, language: 'text'),
        ],
      ),
    );
  }
}

class _RssTab extends StatelessWidget {
  const _RssTab();

  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text('RSS 订阅端点', style: Theme.of(context).textTheme.titleLarge),
          const SizedBox(height: 8),
          const Text('在 RSS 阅读器中添加以下地址即可订阅：', style: TextStyle(color: Colors.grey)),
          const SizedBox(height: 16),
          _RssEndpoint(path: '/feed', desc: '精选内容，每日更新'),
          const SizedBox(height: 12),
          _RssEndpoint(path: '/feed/all', desc: '全部动态，实时更新'),
          const SizedBox(height: 12),
          _RssEndpoint(path: '/feed/daily', desc: '每日日报，每天一篇'),
        ],
      ),
    );
  }
}

class _RssEndpoint extends StatelessWidget {
  final String path;
  final String desc;

  const _RssEndpoint({required this.path, required this.desc});

  @override
  Widget build(BuildContext context) {
    return Card(
      child: ListTile(
        leading: const Icon(Icons.rss_feed),
        title: Text(path, style: const TextStyle(fontFamily: 'monospace')),
        subtitle: Text(desc),
      ),
    );
  }
}

class _RestTab extends StatelessWidget {
  final String curlExample;

  const _RestTab({required this.curlExample});

  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text('REST API 参数', style: Theme.of(context).textTheme.titleLarge),
          const SizedBox(height: 16),
          _ParamsTable(),
          const SizedBox(height: 24),
          Text('示例请求', style: Theme.of(context).textTheme.titleMedium),
          const SizedBox(height: 12),
          CodeBlock(code: curlExample, language: 'bash'),
        ],
      ),
    );
  }
}

class _ParamsTable extends StatelessWidget {
  static const _rows = [
    ['mode', 'selected / all', '筛选精选或全部内容'],
    ['category', 'ai-models / ai-products / industry / paper / tip', '按分类筛选'],
    ['source_type', 'RSS / WEB', '按信源类型筛选'],
    ['q', '关键词字符串', '全文搜索'],
    ['cursor', '游标 ID', '翻页游标（上一页返回）'],
    ['take', '整数，默认 20', '每页条目数，最大 100'],
  ];

  @override
  Widget build(BuildContext context) {
    return Table(
      columnWidths: const {
        0: IntrinsicColumnWidth(),
        1: FlexColumnWidth(2),
        2: FlexColumnWidth(3),
      },
      border: TableBorder.all(color: Colors.grey.withValues(alpha: 0.3), borderRadius: BorderRadius.circular(4)),
      children: [
        TableRow(
          decoration: BoxDecoration(color: Colors.grey.withValues(alpha: 0.1)),
          children: const [
            _TableCell(text: '参数', isHeader: true),
            _TableCell(text: '可选值', isHeader: true),
            _TableCell(text: '说明', isHeader: true),
          ],
        ),
        ..._rows.map(
          (row) => TableRow(
            children: row.map((cell) => _TableCell(text: cell)).toList(),
          ),
        ),
      ],
    );
  }
}

class _TableCell extends StatelessWidget {
  final String text;
  final bool isHeader;

  const _TableCell({required this.text, this.isHeader = false});

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
      child: Text(
        text,
        style: TextStyle(
          fontFamily: isHeader ? null : 'monospace',
          fontWeight: isHeader ? FontWeight.bold : null,
          fontSize: 13,
        ),
      ),
    );
  }
}
