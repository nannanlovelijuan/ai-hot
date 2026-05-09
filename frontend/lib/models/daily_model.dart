/// DailyReport 是日报详情，对应 /api/public/daily 响应。
class DailyReport {
  final String id;
  final String date;
  final DateTime generatedAt;
  final List<DailySection> sections;

  const DailyReport({
    required this.id,
    required this.date,
    required this.generatedAt,
    required this.sections,
  });

  factory DailyReport.fromJson(Map<String, dynamic> json) {
    final content = json['content'] as Map<String, dynamic>? ?? {};
    final sectionList = (content['sections'] as List<dynamic>?) ?? [];
    return DailyReport(
      id: json['id'] as String,
      date: json['date'] as String,
      generatedAt: DateTime.parse(json['generated_at'] as String),
      sections: sectionList.map((s) => DailySection.fromJson(s as Map<String, dynamic>)).toList(),
    );
  }
}

/// DailySection 是日报中按 category 分组的区块。
class DailySection {
  final String category;
  final String title;
  final String digest;
  final List<DailySectionItem> items;

  const DailySection({required this.category, required this.title, required this.digest, required this.items});

  factory DailySection.fromJson(Map<String, dynamic> json) {
    return DailySection(
      category: json['category'] as String,
      title: json['title'] as String,
      digest: json['digest'] as String? ?? '',
      items: (json['items'] as List<dynamic>? ?? [])
          .map((i) => DailySectionItem.fromJson(i as Map<String, dynamic>))
          .toList(),
    );
  }
}

/// DailySectionItem 是日报 section 中的单条条目。
class DailySectionItem {
  final String itemId;
  final String title;
  final String source;
  final String summary;
  final String url;
  final int score;

  const DailySectionItem({
    required this.itemId,
    required this.title,
    required this.source,
    required this.summary,
    required this.url,
    required this.score,
  });

  factory DailySectionItem.fromJson(Map<String, dynamic> json) {
    return DailySectionItem(
      itemId: json['item_id'] as String,
      title: json['title'] as String,
      source: json['source'] as String? ?? '',
      summary: json['summary'] as String? ?? '',
      url: json['url'] as String,
      score: json['score'] as int? ?? 0,
    );
  }
}

/// DailySummary 是历史日报列表项（轻量）。
class DailySummary {
  final String id;
  final String date;
  final String headline;

  const DailySummary({required this.id, required this.date, required this.headline});

  factory DailySummary.fromJson(Map<String, dynamic> json) {
    final content = json['content'] as Map<String, dynamic>? ?? {};
    final sections = content['sections'] as List<dynamic>? ?? [];
    String headline = '';
    if (sections.isNotEmpty) {
      final firstSection = sections[0] as Map<String, dynamic>;
      final items = firstSection['items'] as List<dynamic>? ?? [];
      if (items.isNotEmpty) {
        headline = (items[0] as Map<String, dynamic>)['title'] as String? ?? '';
      }
    }
    return DailySummary(
      id: json['id'] as String,
      date: json['date'] as String,
      headline: headline,
    );
  }
}
