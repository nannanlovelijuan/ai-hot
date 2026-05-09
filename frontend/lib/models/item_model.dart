/// ItemModel 表示一条内容条目，对应后端 /api/public/items 响应中的 item 对象。
class ItemModel {
  final String id;
  final String title;
  final String url;
  final String? sourceName;
  final String? sourceHandle;
  final String? sourceAvatar;
  final DateTime publishedAt;
  final String? summary;
  final String? category;
  final int? score;
  final bool isSelected;
  final String? reason;
  final List<String> tags;
  final List<String> mediaUrls;
  final String status;

  const ItemModel({
    required this.id,
    required this.title,
    required this.url,
    this.sourceName,
    this.sourceHandle,
    this.sourceAvatar,
    required this.publishedAt,
    this.summary,
    this.category,
    this.score,
    required this.isSelected,
    this.reason,
    required this.tags,
    required this.mediaUrls,
    required this.status,
  });

  factory ItemModel.fromJson(Map<String, dynamic> json) {
    return ItemModel(
      id: json['id'] as String,
      title: json['title'] as String,
      url: json['url'] as String,
      sourceName: json['source_name'] as String?,
      sourceHandle: json['source_handle'] as String?,
      sourceAvatar: json['source_avatar'] as String?,
      publishedAt: DateTime.parse(json['published_at'] as String),
      summary: json['summary'] as String?,
      category: json['category'] as String?,
      score: json['score'] as int?,
      isSelected: json['is_selected'] as bool? ?? false,
      reason: json['reason'] as String?,
      tags: (json['tags'] as List<dynamic>?)?.map((e) => e as String).toList() ?? [],
      mediaUrls: (json['media_urls'] as List<dynamic>?)?.map((e) => e as String).toList() ?? [],
      status: json['status'] as String? ?? 'PENDING',
    );
  }
}
