import 'package:flutter/material.dart';
import 'package:provider/provider.dart';
import 'package:url_launcher/url_launcher.dart';
import 'package:ai_hot/models/item_model.dart';
import 'package:ai_hot/providers/items_provider.dart';
import 'package:ai_hot/widgets/timeline/card_head.dart';
import 'package:ai_hot/widgets/timeline/media_grid.dart';
import 'package:ai_hot/widgets/timeline/image_viewer.dart';

/// 单条内容卡片。
class TimelineCard extends StatelessWidget {
  final ItemModel item;

  const TimelineCard({super.key, required this.item});

  @override
  Widget build(BuildContext context) {
    final provider = context.watch<ItemsProvider>();
    final isRead = provider.isRead(item.url);

    return Card(
      margin: const EdgeInsets.symmetric(vertical: 4),
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            CardHead(item: item),
            const SizedBox(height: 8),
            // 可点击标题，已读时置灰
            Opacity(
              opacity: isRead ? 0.4 : 1.0,
              child: GestureDetector(
                onTap: () async {
                  provider.markRead(item.url);
                  final uri = Uri.tryParse(item.url);
                  if (uri != null) await launchUrl(uri, mode: LaunchMode.externalApplication);
                },
                child: Text(
                  item.title,
                  style: const TextStyle(fontSize: 15, fontWeight: FontWeight.w600, height: 1.4),
                ),
              ),
            ),
            if (item.summary != null && item.summary!.isNotEmpty) ...[
              const SizedBox(height: 6),
              Text(item.summary!, style: const TextStyle(fontSize: 13, color: Colors.grey, height: 1.5)),
            ],
            if (item.mediaUrls.isNotEmpty) ...[
              const SizedBox(height: 8),
              MediaGrid(
                urls: item.mediaUrls,
                onTap: (i) => ImageViewerDialog.show(context, item.mediaUrls, i),
              ),
            ],
            if (item.tags.isNotEmpty) ...[
              const SizedBox(height: 8),
              Wrap(
                spacing: 6,
                children: item.tags
                    .map((tag) => Chip(
                          label: Text(tag, style: const TextStyle(fontSize: 11)),
                          padding: EdgeInsets.zero,
                          materialTapTargetSize: MaterialTapTargetSize.shrinkWrap,
                        ))
                    .toList(),
              ),
            ],
            if (item.isSelected && item.reason != null) ...[
              const SizedBox(height: 8),
              Container(
                padding: const EdgeInsets.all(8),
                decoration: BoxDecoration(
                  color: Colors.amber.withValues(alpha: 0.1),
                  borderRadius: BorderRadius.circular(6),
                  border: Border.all(color: Colors.amber.withValues(alpha: 0.3)),
                ),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    const Icon(Icons.star, size: 14, color: Colors.amber),
                    const SizedBox(width: 6),
                    Expanded(
                      child: Text(item.reason!, style: const TextStyle(fontSize: 12, color: Colors.amber)),
                    ),
                  ],
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}
