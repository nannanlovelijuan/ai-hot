# 精选页 规格变更

## ADDED Requirements

### Requirement: 分类筛选

系统 SHALL 在精选页顶部显示 SegmentedButton，选项为"全部 / 模型 / 产品 / 行业 / 论文 / 技巧"，对应 API 的 category 参数值。

#### Scenario: 切换分类刷新列表

- GIVEN 当前分类为"全部"，列表已加载
- WHEN 点击"模型"Tab
- THEN 列表清空并重新加载，API 请求带 `category=ai-models`，所有显示条目 category=ai-models

### Requirement: 搜索框

系统 SHALL 在精选页提供搜索框，输入 debounce 500ms 后触发 API 请求（`?q=`参数）。

#### Scenario: 搜索触发

- GIVEN 搜索框输入 "GPT"
- WHEN 500ms 后
- THEN 发起 GET `/api/public/items?mode=selected&q=GPT` 请求，列表更新

#### Scenario: 清空搜索恢复

- GIVEN 搜索框有内容，列表为搜索结果
- WHEN 清空搜索框
- THEN 列表恢复为无搜索词的结果

### Requirement: 无限滚动

系统 SHALL 在列表滚动到距底部 200px 时自动触发加载下一页（使用上一页返回的 next_cursor）。

#### Scenario: 触底加载

- GIVEN 首页 40 条已加载，next_cursor 非 null
- WHEN 用户滚动到距底部 200px
- THEN 自动发起下一页请求，新条目追加到列表末尾

#### Scenario: 加载中不重复请求

- GIVEN 正在加载下一页
- WHEN 用户继续滚动触发加载条件
- THEN 不发起重复请求（isLoading=true 时跳过）

### Requirement: 已读置灰

系统 SHALL 在用户点击条目标题后：1）调用 `launchUrl` 打开浏览器，2）将该 URL 标记为已读（SharedPreferences），3）该条目 title 的 Opacity 变为 0.4。已读状态在 App 重启后保持。

#### Scenario: 点击标题置灰

- GIVEN 条目 URL 未读
- WHEN 点击 TimelineCard 标题
- THEN title 文字 Opacity=0.4，launchUrl 被调用，SharedPreferences 写入该 URL

#### Scenario: 重启后已读状态恢复

- GIVEN 某 URL 已标记为已读
- WHEN App 重启后加载同一条目
- THEN 该条目 title Opacity=0.4
