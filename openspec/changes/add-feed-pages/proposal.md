# add-feed-pages：信息流页面

## 背景

精选页（`/`）和全部动态页（`/all`）是 AI HOT 的核心内容展示面。两页共用 Timeline 组件，支持分类筛选、全文搜索、无限滚动，以及已读置灰和图片大图查看。

## 目标

- 实现 TimelineItem 组件树（TimelineDay → TimelineCard → CardHead/Title/Summary/MediaGrid/TagRow/ReasonRow）
- 实现精选页 `/`：分类 SegmentedButton 筛选 + 搜索框 + 无限滚动游标分页
- 实现全部动态页 `/all`：双层筛选（信源类型 × 分类）+ 40 条/页翻页器
- 实现已读置灰（SharedPreferences 持久化）
- 实现图片大图查看器（Dialog 全屏 + 左右滑动）

## 非目标

- 不实现后端 API（依赖 add-backend-api 完成）
- 开发阶段使用 fixture JSON 文件模拟 API 响应

## 影响范围

- 新增 `frontend/lib/widgets/timeline/`（多个组件文件）
- 新增 `frontend/lib/pages/selected_page.dart`
- 新增 `frontend/lib/pages/all_page.dart`
- 新增 `frontend/lib/providers/items_provider.dart`
- 新增 `frontend/lib/api/items_api.dart`

## 成功标准

- 精选页首屏显示 20 条，滚动到底部自动加载下一页
- 点击分类 Tab 后列表刷新为对应分类内容
- 点击条目标题后标题变灰（Opacity 0.4），重启 App 后状态保持
- 点击图片打开全屏 Dialog，多图可左右滑动
- 桌面和移动端布局均无溢出报错
