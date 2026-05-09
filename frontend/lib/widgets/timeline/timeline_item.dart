import 'package:flutter/material.dart';

/// 时间轴轨道装饰（竖线 + 圆点），包裹 child。
class TimelineItem extends StatelessWidget {
  final Widget child;
  final bool isFirst;
  final bool isLast;

  const TimelineItem({
    super.key,
    required this.child,
    this.isFirst = false,
    this.isLast = false,
  });

  @override
  Widget build(BuildContext context) {
    final lineColor = Colors.grey.withValues(alpha: 0.3);
    return IntrinsicHeight(
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          SizedBox(
            width: 24,
            child: Column(
              children: [
                if (!isFirst)
                  Expanded(flex: 1, child: Container(width: 2, color: lineColor)),
                Container(
                  width: 8,
                  height: 8,
                  decoration: BoxDecoration(
                    color: Theme.of(context).colorScheme.primary,
                    shape: BoxShape.circle,
                  ),
                ),
                if (!isLast)
                  Expanded(flex: 10, child: Container(width: 2, color: lineColor)),
              ],
            ),
          ),
          const SizedBox(width: 8),
          Expanded(child: child),
        ],
      ),
    );
  }
}
