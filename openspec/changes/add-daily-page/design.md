# add-daily-page：设计文档

## 推荐方案

日报页共用一个 `DailyPage` Widget，根据路由参数 `:date` 决定加载哪一天（无参数则加载最新）。桌面端侧边栏和移动端下拉选择器作为同一个 `DailyProvider` 的两种 UI 入口，状态共享。

## 关键取舍

| 设计点 | 选择 | 理由 |
|---|---|---|
| 路由 `/daily` 和 `/daily/:date` | 共用同一 Widget | 逻辑相同，避免重复；router 层转换参数 |
| 历史列表 | 一次性加载全部历史（`/api/public/dailies?take=365`） | 历史条目不多（约 365 条/年），一次加载后本地排序，无需翻页 |
| 侧边栏分组 | 按月 ExpansionTile | 与 PLAN.md 一致；月份是自然导航单位 |
| 移动端日期选择 | 自定义下拉 DropdownButton | 系统 DatePicker 不适合历史浏览体验 |

## 页面结构

```mermaid
flowchart TD
    Router["/daily 或 /daily/:date"] --> DailyPage
    DailyPage --> LB[LayoutBuilder]
    LB --> |>= 768px| Desktop[Row布局]
    LB --> |< 768px| Mobile[Column布局]
    Desktop --> Sidebar[HistorySidebar\n200px 固定]
    Desktop --> Content[DailyContent flex:1]
    Mobile --> DateSelector[DateSelector 下拉]
    Mobile --> Content
    Content --> |DailyProvider| Sections[Section 列表]
    Sections --> SectionCard["SectionCard\n(序号 + 标题 + 条目数)"]
    SectionCard --> DailyItem["DailyItem\n(h3 + 来源 + 摘要 + 链接)"]
```

## DailyProvider 设计

```dart
class DailyProvider extends ChangeNotifier {
  DailyReport? _current;
  List<DailySummary> _history = []; // 历史日报摘要列表
  String? _selectedDate;            // "2026-05-09" 格式

  Future<void> loadCurrent() async { ... }
  Future<void> loadByDate(String date) async { ... }
  Future<void> loadHistory() async { ... }
  void selectDate(String date) { _selectedDate = date; loadByDate(date); }

  // 历史按月分组
  Map<String, List<DailySummary>> get groupedHistory { ... }
}
```

## 历史侧边栏

```dart
// widgets/daily/history_sidebar.dart
ListView(children: [
  for (final month in provider.groupedHistory.keys)
    ExpansionTile(
      title: Text(month),          // "2026年5月"
      initiallyExpanded: isCurrentMonth,
      children: [
        for (final day in provider.groupedHistory[month]!)
          ListTile(
            selected: day.date == provider.selectedDate,
            title: Text(day.date.substring(8, 10)),    // "09"
            subtitle: Text(day.headline, maxLines: 1, overflow: TextOverflow.ellipsis),
            onTap: () => provider.selectDate(day.date),
          )
      ],
    )
])
```

## SectionCard 布局

```
┌─────────────────────────────────────┐
│ ① AI 模型  ·  3 条                  │
├─────────────────────────────────────┤
│ ### GPT-5 发布，性能大幅提升         │
│ [OpenAI Blog] 2026-05-08            │
│ 摘要文本...                          │
│ [查看原文 →]                         │
├─────────────────────────────────────┤
│ ### ...                             │
└─────────────────────────────────────┘
```

## 数据模型

```dart
class DailyReport {
  final String id;
  final String date;          // "2026-05-09"
  final DateTime generatedAt;
  final List<DailySection> sections;
}

class DailySection {
  final String category;      // "ai-models"
  final String title;         // "AI 模型"
  final List<DailySectionItem> items;
}

class DailySectionItem {
  final String title;
  final String source;
  final String summary;
  final String url;
  final int score;
}
```

## 错误处理

- 指定日期不存在：显示"该日期暂无日报"，提供返回最新日报的链接
- API 请求失败：显示错误提示 + 重试按钮
- 历史列表加载失败：侧边栏显示"加载失败"，不影响当前日报内容展示

## 测试策略

- Widget test：DailyPage 加载 fixture 数据后正确渲染 section 数量
- Widget test：侧边栏点击历史日期后内容区更新
- Widget test：移动端（宽度 375px）下拉选择器可见，侧边栏不可见
- Widget test：不存在日期显示空状态 Widget

## 兼容性

依赖 `add-flutter-shell` 完成后替换占位页面。
