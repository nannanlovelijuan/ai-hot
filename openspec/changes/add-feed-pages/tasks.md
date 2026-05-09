# 实现任务

## 1. 数据模型与 API 客户端

- [ ] 1.1 创建 `frontend/lib/models/item_model.dart`，定义 `ItemModel` 类：包含 id、title、url、sourceName、sourceHandle、sourceAvatar、publishedAt、summary、category、score、isSelected、reason、tags、mediaUrls、status 字段；实现 `fromJson(Map)` 工厂方法
  - 涉及文件：`frontend/lib/models/item_model.dart`（新建）
  - 覆盖需求：`timeline-component: TimelineCard 结构`
  - 验证：`flutter analyze` 零错误；单元测试验证 `ItemModel.fromJson(fixture)` 正确解析所有字段

- [ ] 1.2 创建 `frontend/lib/api/items_api.dart`，定义 `ItemsApi` 抽象类和两个实现：`RealItemsApi`（Dio 调用 `/api/public/items`，支持 mode/category/**source_type**/q/cursor/take 参数）和 `FixtureItemsApi`（读取 `assets/fixtures/items.json`，用于开发调试）；通过 `--dart-define=USE_FIXTURES=true` 显式开关切换，不绑定 `kDebugMode`
  - 涉及文件：`frontend/lib/api/items_api.dart`（新建）、`assets/fixtures/items.json`（新建，含 5 条 mock ItemModel 数据）
  - 覆盖需求：`selected-page: 分类筛选`、`selected-page: 搜索框`
  - 验证：`flutter analyze` 零错误；`FixtureItemsApi` 在 Widget test 中返回正确条目数

## 2. ItemsProvider

- [ ] 2.1 创建 `frontend/lib/providers/items_provider.dart`，实现 `ItemsProvider extends ChangeNotifier`：字段 `_items`、`_nextCursor`、`_isLoading`、`_readUrls`（从 SharedPreferences 加载）；实现 `loadFirst(category, q)`（清空列表重新加载）、`loadMore()`（使用 next_cursor，isLoading=true 时跳过）、`markRead(url)`（写 SharedPreferences + notifyListeners）、`isRead(url)` 方法
  - 涉及文件：`frontend/lib/providers/items_provider.dart`（新建）
  - 覆盖需求：`selected-page: 无限滚动`、`selected-page: 已读置灰`
  - 验证：单元测试：调用两次 `loadMore()` 时第一次未完成时第二次被跳过（isLoading=true）；`markRead(url)` 后 `isRead(url)` 为 true

## 3. Timeline 基础组件

- [ ] 3.1 创建 `frontend/lib/widgets/timeline/score_badge.dart`，实现 `ScoreBadge`：接受 `score: int` 参数，显示分数数字，背景色由 `AppColors.forScore(score)` 决定
  - 涉及文件：`frontend/lib/widgets/timeline/score_badge.dart`（新建）
  - 覆盖需求：`timeline-component: ScoreBadge 颜色`
  - 验证：Widget test：score=80 时 badge Container 背景色为 `AppColors.scoreGreen`；score=60 时为 `AppColors.scoreOrange`；score=59 时为 `AppColors.scoreGray`

- [ ] 3.2 创建 `frontend/lib/widgets/timeline/media_grid.dart`，实现 `MediaGrid`：接受 `urls: List<String>` 和 `onTap: Function(int)` 参数；1 张图全宽，2-4 张 2 列 GridView
  - 涉及文件：`frontend/lib/widgets/timeline/media_grid.dart`（新建）
  - 覆盖需求：`timeline-component: MediaGrid 布局`
  - 验证：Widget test（宽度 400px）：1 图宽度等于父容器；3 图显示 2 列，不超出父容器宽度

- [ ] 3.3 创建 `frontend/lib/widgets/timeline/image_viewer.dart`，实现 `ImageViewerDialog`：接受 `urls` 和 `initialIndex`，使用 `PageView.builder` 包裹 `InteractiveViewer + CachedNetworkImage`；由 `showDialog` 打开
  - 涉及文件：`frontend/lib/widgets/timeline/image_viewer.dart`（新建）
  - 覆盖需求：`selected-page: 已读置灰`（图片大图查看器，设计文档要求）
  - 验证：Widget test：点击 MediaGrid 中的图片后 `find.byType(ImageViewerDialog)` 存在

- [ ] 3.4 创建 `frontend/lib/widgets/timeline/card_head.dart`，实现 `CardHead`：显示头像（CachedNetworkImage，失败时显示默认图标）、来源名、handle、ScoreBadge
  - 涉及文件：`frontend/lib/widgets/timeline/card_head.dart`（新建）
  - 覆盖需求：`timeline-component: TimelineCard 结构`
  - 验证：`flutter analyze` 零错误；Widget test：头像 URL 为空时显示默认图标

- [ ] 3.5 创建 `frontend/lib/widgets/timeline/timeline_card.dart`，实现 `TimelineCard`：按顺序渲染 CardHead、可点击标题（`Opacity` 包裹，`isRead` 时 opacity=0.4，点击调用 `provider.markRead` + `launchUrl`）、摘要、MediaGrid（urls 非空时）、TagRow（tags 非空时）、ReasonRow（is_selected=true 时）
  - 涉及文件：`frontend/lib/widgets/timeline/timeline_card.dart`（新建）
  - 覆盖需求：`timeline-component: TimelineCard 结构`、`selected-page: 已读置灰`
  - 验证：Widget test：is_selected=false 时无 ReasonRow；mediaUrls 为空时无 MediaGrid；点击标题后 `markRead` 被调用，title Opacity 变为 0.4

- [ ] 3.6 创建 `frontend/lib/widgets/timeline/timeline_item.dart` 和 `timeline_day.dart`，实现时间轴轨道（竖线+圆点）和按天分组头部（"5月9日"格式）；`TimelinePage` 使用 `ListView.builder` 按天分组渲染
  - 涉及文件：`frontend/lib/widgets/timeline/timeline_item.dart`（新建）、`frontend/lib/widgets/timeline/timeline_day.dart`（新建）
  - 覆盖需求：`timeline-component: 按天分组渲染`、`timeline-component: TimelineRail 竖线圆点`
  - 验证：Widget test（10 条 items，5 条 5月9日 + 5 条 5月8日）：渲染后有 2 个 DayHeader、10 个 TimelineCard

## 4. 精选页

- [ ] 4.1 替换 `frontend/lib/pages/selected_page.dart` 为完整实现：顶部 SegmentedButton（全部/模型/产品/行业/论文/技巧）、搜索框（debounce 500ms 触发 `loadFirst`）、`ScrollController` 监听滚动距底部 200px 时调用 `loadMore`；使用 `Consumer<ItemsProvider>` 渲染 Timeline 组件树；显示 loading 指示和空状态 Widget
  - 涉及文件：`frontend/lib/pages/selected_page.dart`（修改）
  - 覆盖需求：`selected-page: 分类筛选`、`selected-page: 搜索框`、`selected-page: 无限滚动`
  - 验证：Widget test（FixtureApi）：切换分类 Tab 后 `loadFirst` 被调用且 category 参数正确；搜索 500ms 后 loadFirst 带 q 参数；scroll 到底部触发 loadMore

## 5. 全部动态页

- [ ] 5.1 替换 `frontend/lib/pages/all_page.dart` 为完整实现：双层筛选（信源类型 Row + 分类 SegmentedButton）、翻页器（上一页/页码/下一页，last page 时禁用"下一页"）、复用 `TimelineDay` 和 `TimelineCard` 组件；API 参数传递信源类型和分类组合
  - 涉及文件：`frontend/lib/pages/all_page.dart`（修改）
  - 覆盖需求：`all-dynamics-page: 双层筛选`、`all-dynamics-page: 翻页器`、`all-dynamics-page: 复用 Timeline 组件`
  - 验证：Widget test：next_cursor=null 时"下一页"按钮 disabled；使用与精选页相同的 `TimelineCard` class（无重复实现）

## 6. 最终验证

- [ ] 6.1 全量 Widget 测试和视觉验收
  - 涉及文件：无需修改
  - 覆盖需求：所有 specs 成功标准
  - 验证：`cd frontend && flutter test` 全部通过；手动在 Chrome 运行（宽度 400px 和 1280px）：无 overflow；点击标题置灰，重启后保持；图片大图查看器可左右滑动
