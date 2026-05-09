# add-feed-pages：设计文档

## 推荐方案

Timeline 组件树自下而上构建（先 TimelineCard，再 TimelineItem，再 TimelinePage），确保每个子组件可独立测试。Provider 层管理分页状态和已读 URL 集合。开发阶段用 `assets/fixtures/items.json` 作为 mock 数据，`ItemsApi` 通过显式环境开关（如 `--dart-define=USE_FIXTURES=true`）切换实现，不直接绑定 `kDebugMode`。

## 关键取舍

| 设计点 | 选择 | 理由 |
|---|---|---|
| 无限滚动 | ScrollController + listener | 比 `ListView.builder` + sliver 组合更容易控制 loading 态 |
| 已读持久化 | SharedPreferences Set\<String\>（存 URL） | 数量有限（数千条），不需要 SQLite |
| 图片查看器 | PageView + Dialog | 系统 Dialog 避免引入额外包；PageView 支持滑动 |
| 分类筛选状态 | 页面级 StatefulWidget | 不需要跨页共享，不进 Provider |
| API 切换 | `ItemsApi` 接口 + 两种实现（fixture/real） | 通过显式环境开关切换，避免把构建模式和数据源选择耦合 |

## 组件树

```mermaid
classDiagram
    class TimelinePage {
        -ScrollController controller
        -ItemsProvider provider
        +build()
    }
    class TimelineDay {
        +date: DateTime
        +items: List~TimelineItem~
    }
    class TimelineItem {
        +item: ItemModel
    }
    class TimelineCard {
        +item: ItemModel
    }
    class CardHead {
        +avatarUrl: String
        +sourceName: String
        +score: int
    }
    class ScoreBadge {
        +score: int
        +color: Color
    }
    class MediaGrid {
        +urls: List~String~
        +onTap: void Function(int index)
    }
    class ImageViewer {
        +urls: List~String~
        +initialIndex: int
    }
    TimelinePage --> TimelineDay
    TimelineDay --> TimelineItem
    TimelineItem --> TimelineCard
    TimelineCard --> CardHead
    TimelineCard --> MediaGrid
    CardHead --> ScoreBadge
    MediaGrid ..> ImageViewer : 点击打开 Dialog
```

## Provider 设计

```dart
class ItemsProvider extends ChangeNotifier {
  List<ItemModel> _items = [];
  String? _nextCursor;
  bool _isLoading = false;
  Set<String> _readUrls = {};   // 已读 URL 集合

  Future<void> loadFirst({String? category, String? q}) async { ... }
  Future<void> loadMore() async { ... }
  void markRead(String url) async { ... } // 写 SharedPreferences
  bool isRead(String url) => _readUrls.contains(url);
}
```

## 精选页 vs 全部页差异

| 维度 | 精选页 `/` | 全部页 `/all` |
|---|---|---|
| API 参数 | `mode=selected` | `mode=all` |
| 筛选 UI | 单层 SegmentedButton（6 分类） | 双层（信源类型 × 分类） |
| 分页方式 | 无限滚动（游标） | 翻页器（40 条/页） |
| 搜索框 | 有 | 无 |

## 已读置灰实现

```dart
// TimelineCard 内
Opacity(
  opacity: provider.isRead(item.url) ? 0.4 : 1.0,
  child: InkWell(
    onTap: () {
      provider.markRead(item.url);
      launchUrl(Uri.parse(item.url));
    },
    child: Text(item.title, style: titleStyle),
  ),
)
```

## 图片查看器

```dart
// MediaGrid 点击后
showDialog(context, builder: (_) => ImageViewerDialog(
  urls: item.mediaUrls,
  initialIndex: tappedIndex,
));

// ImageViewerDialog 内部
PageView.builder(
  controller: PageController(initialPage: initialIndex),
  itemBuilder: (_, i) => InteractiveViewer(child: CachedNetworkImage(...)),
)
```

## 数据流

```mermaid
sequenceDiagram
    participant Page as SelectedPage
    participant Provider as ItemsProvider
    participant Api as ItemsApi
    participant Backend as GET /api/public/items

    Page->>Provider: loadFirst(category: null)
    Provider->>Api: fetchItems(mode: selected, take: 40)
    Api->>Backend: HTTP GET
    Backend-->>Api: {items: [...], next_cursor: "xxx"}
    Api-->>Provider: ItemsResponse
    Provider-->>Page: notifyListeners()
    Page->>Page: 渲染 TimelineDay 列表

    Note over Page: 用户滚动到底部
    Page->>Provider: loadMore()
    Provider->>Api: fetchItems(cursor: "xxx")
```

## 错误处理

- API 请求失败：显示错误 Banner，提供重试按钮
- 空列表：显示"暂无内容"占位图
- 图片加载失败：`cached_network_image` 显示错误占位图标

## 测试策略

- Widget test：TimelineCard 显示正确 score badge 颜色
- Widget test：点击标题后 Opacity 变为 0.4
- Widget test：MediaGrid 1 图全宽，2-4 图 2 列
- 集成测试：fixture 数据加载后列表显示正确条目数
- Widget test：宽度 400px 和 1024px 均无 overflow 错误

## 兼容性

依赖 `add-flutter-shell` 完成后，在 shell 的占位文件路径上直接替换实现。
