import 'package:cached_network_image/cached_network_image.dart';
import 'package:flutter/material.dart';

/// 关于页面：项目介绍和联系方式。
class AboutPage extends StatelessWidget {
  const AboutPage({super.key});

  @override
  Widget build(BuildContext context) {
    final colorScheme = Theme.of(context).colorScheme;
    return SingleChildScrollView(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Container(
            padding: const EdgeInsets.symmetric(vertical: 64, horizontal: 24),
            color: colorScheme.surface,
            child: const Column(
              children: [
                Text(
                  'AI HOT',
                  style: TextStyle(fontSize: 48, fontWeight: FontWeight.bold),
                  textAlign: TextAlign.center,
                ),
                SizedBox(height: 12),
                Text(
                  '每日精选 AI 行业动态，让你不错过任何重要信息',
                  style: TextStyle(fontSize: 18, color: Colors.grey),
                  textAlign: TextAlign.center,
                ),
              ],
            ),
          ),
          const Divider(height: 1),
          Padding(
            padding: const EdgeInsets.all(24),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text('项目介绍', style: Theme.of(context).textTheme.titleLarge),
                const SizedBox(height: 12),
                const Text(
                  'AI HOT 是一个 AI 行业内容聚合平台，自动抓取 RSS 订阅源和 X 账号动态，'
                  '通过 AI 模型对内容进行摘要生成、评分分类和精选推荐，'
                  '每日 02:00 自动生成当日 AI 行业日报。',
                  style: TextStyle(fontSize: 15, height: 1.7),
                ),
                const SizedBox(height: 8),
                const Text(
                  '内容覆盖 AI 模型、AI 产品、行业动态、学术论文和实用技巧五大分类，'
                  '支持 RSS 订阅，并提供 REST API 方便接入各类 AI Agent。',
                  style: TextStyle(fontSize: 15, height: 1.7),
                ),
                const SizedBox(height: 32),
                Text('联系我们', style: Theme.of(context).textTheme.titleLarge),
                const SizedBox(height: 16),
                Row(
                  mainAxisAlignment: MainAxisAlignment.center,
                  children: [
                    _QrcodeCard(title: '微信', imageUrl: '', icon: Icons.chat_bubble_outline),
                    const SizedBox(width: 24),
                    _QrcodeCard(title: '飞书', imageUrl: '', icon: Icons.groups_outlined),
                  ],
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _QrcodeCard extends StatelessWidget {
  final String title;
  final String imageUrl;
  final IconData icon;

  const _QrcodeCard({required this.title, required this.imageUrl, required this.icon});

  @override
  Widget build(BuildContext context) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          children: [
            SizedBox(
              width: 120,
              height: 120,
              child: imageUrl.isNotEmpty
                  ? CachedNetworkImage(
                      imageUrl: imageUrl,
                      errorWidget: (context, url, error) => Icon(icon, size: 48),
                    )
                  : Icon(icon, size: 48),
            ),
            const SizedBox(height: 8),
            Text(title, style: const TextStyle(fontWeight: FontWeight.w500)),
          ],
        ),
      ),
    );
  }
}
