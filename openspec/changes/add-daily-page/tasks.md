# 实现任务

## 1. 数据模型与 API 客户端

- [ ] 1.1 创建 `frontend/lib/models/daily_model.dart`，定义 `DailyReport`（id、date、generatedAt、sections）、`DailySection`（category、title、items）、`DailySectionItem`（title、source、summary、url、score）和 `DailySummary`（id、date、headline 从 sections[0].items[0].title 取）；实现各类的 `fromJson` 工厂方法
  - 涉及文件：`frontend/lib/models/daily_model.dart`（新建）
  - 覆盖需求：`daily-detail: 最新日报加载`
  - 验证：`flutter analyze` 零错误；单元测试验证 `DailyReport.fromJson(fixture)` 正确解析 sections 数组

- [ ] 1.2 创建 `frontend/lib/api/daily_api.dart`，定义 `DailyApi` 抽象类和 `RealDailyApi`（Dio 调用 `/api/public/daily`、`/api/public/daily/:date`、`/api/public/dailies?take=365`）及 `FixtureDailyApi`（读 `assets/fixtures/daily.json`）
  - 涉及文件：`frontend/lib/api/daily_api.dart`（新建）、`assets/fixtures/daily.json`（新建，含 2 期 mock 日报数据，含历史列表）
  - 覆盖需求：`daily-detail: 最新日报加载`、`daily-detail: 指定日期日报加载`
  - 验证：`flutter analyze` 零错误

## 2. DailyProvider

- [ ] 2.1 创建 `frontend/lib/providers/daily_provider.dart`，实现 `DailyProvider extends ChangeNotifier`：字段 `_current`（当前日报）、`_history`（`List<DailySummary>`，一次性加载）、`_selectedDate`；实现 `loadCurrent()`、`loadByDate(date)`、`loadHistory()`、`selectDate(date)`（切换并调用 loadByDate）；`groupedHistory`（按月分组的 getter：`Map<String, List<DailySummary>>`）
  - 涉及文件：`frontend/lib/providers/daily_provider.dart`（新建）
  - 覆盖需求：`history-sidebar: 按月分组展示`、`history-sidebar: 点击日期切换内容`
  - 验证：单元测试：`groupedHistory` 将跨月历史正确分组为 "2026年5月" 和 "2026年4月"；`selectDate("2026-05-08")` 后 `_selectedDate == "2026-05-08"`

## 3. 日报详情组件

- [ ] 3.1 创建 `frontend/lib/widgets/daily/daily_section_card.dart`，实现 `DailySectionCard`：显示序号（①②③ 等 Unicode 圆圈数字）+ 分类名 + 条目数（"AI 模型 · 3条"）；section 内每条渲染 `DailyItemRow`（h3 标题 + 来源 badge + 摘要 + "查看原文 →" 链接）
  - 涉及文件：`frontend/lib/widgets/daily/daily_section_card.dart`（新建）
  - 覆盖需求：`daily-detail: Section 渲染`
  - 验证：Widget test：section items 数量=5 时 header 显示"· 5条"；点击"查看原文 →" 调用 launchUrl

- [ ] 3.2 创建 `frontend/lib/pages/daily_page.dart`（替换占位），实现 `DailyPage`：接收可选 `date` 参数；使用 LayoutBuilder 在 >= 768px 时显示 `Row`（200px `HistorySidebar` + `Expanded` 内容区），< 768px 时显示 Column（`DateSelector` 下拉 + 内容区）；内容区显示日报标题（"YYYY年M月D日 AI HOT 日报"）+ `DailySectionCard` 列表；指定日期不存在时显示空状态 Widget + 返回最新日报链接
  - 涉及文件：`frontend/lib/pages/daily_page.dart`（修改）
  - 覆盖需求：`daily-detail: 最新日报加载`、`daily-detail: 指定日期日报加载`、`daily-detail: Section 渲染`、`daily-detail: 响应式布局`、`daily-detail: 日期不存在时显示空状态`
  - 验证：Widget test（FixtureApi）：宽度=1200 时 HistorySidebar 可见；宽度=375 时 DateSelector 可见；访问 `/daily/2099-01-01` 显示空状态 Widget

## 4. 历史侧边栏

- [ ] 4.1 创建 `frontend/lib/widgets/daily/history_sidebar.dart`，实现 `HistorySidebar`：使用 `Consumer<DailyProvider>` 读取 `groupedHistory`；每月为一个 `ExpansionTile`（当前月 `initiallyExpanded: true`）；每天为 `ListTile`（`selected: day.date == provider.selectedDate`）：显示日期数字（"09"）+ headline 一行截断（`maxLines: 1, overflow: TextOverflow.ellipsis`）；点击调用 `provider.selectDate` + `context.go('/daily/${date}')`
  - 涉及文件：`frontend/lib/widgets/daily/history_sidebar.dart`（新建）
  - 覆盖需求：`history-sidebar: 按月分组展示`、`history-sidebar: 每日条目显示`、`history-sidebar: 当前日期高亮`、`history-sidebar: 点击日期切换内容`
  - 验证：Widget test：跨月历史数据正确分为 2 个 ExpansionTile；selectedDate="2026-05-09" 时对应 ListTile selected=true；超长标题显示 "..."

- [ ] 4.2 创建 `frontend/lib/widgets/daily/date_selector.dart`，实现移动端 `DateSelector`：`DropdownButton<String>`，选项为全部历史日期（格式 "YYYY-MM-DD"），选择后调用 `provider.selectDate`
  - 涉及文件：`frontend/lib/widgets/daily/date_selector.dart`（新建）
  - 覆盖需求：`history-sidebar: 移动端日期下拉选择器`
  - 验证：Widget test（宽度=375）：DateSelector 可见；选择日期后 provider.selectedDate 更新

## 5. 路由集成

- [ ] 5.1 确认 go_router 中 `/daily` 和 `/daily/:date` 均将 date 参数传给 `DailyPage`，在 `DailyPage` 的 `initState` 中调用 `provider.loadCurrent()`（无 date）或 `provider.loadByDate(date)`（有 date），并调用 `provider.loadHistory()`
  - 涉及文件：`frontend/lib/router.dart`（修改）、`frontend/lib/pages/daily_page.dart`（修改）
  - 覆盖需求：`daily-detail: 指定日期日报加载`、`history-sidebar: 点击日期切换内容`
  - 验证：Widget test：路由 `/daily/2026-05-08` 渲染后 `provider.selectedDate == "2026-05-08"`；URL 随侧边栏点击更新

## 6. 最终验证

- [ ] 6.1 全量测试和视觉验收
  - 涉及文件：无需修改
  - 覆盖需求：所有 specs 成功标准
  - 验证：`flutter test` 全部通过；手动在 Chrome 验证：桌面端侧边栏月份折叠展开正常；当前日期高亮；移动端下拉切换日期内容更新；不存在日期显示空状态
