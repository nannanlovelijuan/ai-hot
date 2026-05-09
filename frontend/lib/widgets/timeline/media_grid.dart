import 'package:cached_network_image/cached_network_image.dart';
import 'package:flutter/material.dart';

/// 媒体图片网格：1 张全宽，2-4 张 2 列 GridView。
class MediaGrid extends StatelessWidget {
  final List<String> urls;
  final void Function(int index)? onTap;

  const MediaGrid({super.key, required this.urls, this.onTap});

  @override
  Widget build(BuildContext context) {
    if (urls.isEmpty) return const SizedBox.shrink();
    if (urls.length == 1) {
      return GestureDetector(
        onTap: () => onTap?.call(0),
        child: ClipRRect(
          borderRadius: BorderRadius.circular(8),
          child: CachedNetworkImage(
            imageUrl: urls[0],
            width: double.infinity,
            fit: BoxFit.cover,
            errorWidget: (context, url, error) => const _ErrorPlaceholder(),
          ),
        ),
      );
    }
    return GridView.builder(
      shrinkWrap: true,
      physics: const NeverScrollableScrollPhysics(),
      gridDelegate: const SliverGridDelegateWithFixedCrossAxisCount(
        crossAxisCount: 2,
        crossAxisSpacing: 4,
        mainAxisSpacing: 4,
      ),
      itemCount: urls.length > 4 ? 4 : urls.length,
      itemBuilder: (context, index) {
        return GestureDetector(
          onTap: () => onTap?.call(index),
          child: ClipRRect(
            borderRadius: BorderRadius.circular(4),
            child: CachedNetworkImage(
              imageUrl: urls[index],
              fit: BoxFit.cover,
              errorWidget: (context, url, error) => const _ErrorPlaceholder(),
            ),
          ),
        );
      },
    );
  }
}

class _ErrorPlaceholder extends StatelessWidget {
  const _ErrorPlaceholder();

  @override
  Widget build(BuildContext context) {
    return Container(
      color: Colors.grey.withValues(alpha: 0.2),
      child: const Icon(Icons.broken_image, color: Colors.grey),
    );
  }
}
