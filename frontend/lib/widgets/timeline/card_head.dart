import 'package:cached_network_image/cached_network_image.dart';
import 'package:flutter/material.dart';
import 'package:ai_hot/models/item_model.dart';
import 'package:ai_hot/widgets/timeline/score_badge.dart';

/// 卡片头部：头像 + 来源名 + handle + ScoreBadge。
class CardHead extends StatelessWidget {
  final ItemModel item;

  const CardHead({super.key, required this.item});

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        _Avatar(avatarUrl: item.sourceAvatar),
        const SizedBox(width: 8),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                item.sourceName ?? '未知来源',
                style: const TextStyle(fontWeight: FontWeight.w600, fontSize: 13),
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
              ),
              if (item.sourceHandle != null)
                Text(
                  item.sourceHandle!,
                  style: const TextStyle(fontSize: 11, color: Colors.grey),
                ),
            ],
          ),
        ),
        if (item.score != null) ScoreBadge(score: item.score!),
      ],
    );
  }
}

class _Avatar extends StatelessWidget {
  final String? avatarUrl;

  const _Avatar({this.avatarUrl});

  @override
  Widget build(BuildContext context) {
    if (avatarUrl == null || avatarUrl!.isEmpty) {
      return const CircleAvatar(radius: 18, child: Icon(Icons.person, size: 18));
    }
    return CachedNetworkImage(
      imageUrl: avatarUrl!,
      imageBuilder: (_, img) => CircleAvatar(radius: 18, backgroundImage: img),
      errorWidget: (context, url, error) => const CircleAvatar(radius: 18, child: Icon(Icons.person, size: 18)),
    );
  }
}
