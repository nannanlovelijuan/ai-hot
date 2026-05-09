# 全部动态页 规格变更

## ADDED Requirements

### Requirement: 双层筛选

系统 SHALL 在全部动态页（`/all`）提供双层筛选：第一层为信源类型（一手信源 / 资讯 / 推文），第二层为分类（与精选页相同的 6 个 Tab）。两层独立，组合后形成 API 查询参数。

#### Scenario: 信源类型筛选

- GIVEN 选择信源类型 = "推文"（对应 X_ACCOUNT source type）
- WHEN 列表刷新
- THEN 所有显示条目的 source 类型为 X_ACCOUNT

#### Scenario: 双层组合筛选

- GIVEN 信源类型 = "资讯"，分类 = "行业"
- WHEN 列表刷新
- THEN API 请求包含对应过滤参数，所有条目同时满足两个条件

### Requirement: 翻页器

系统 SHALL 在全部动态页使用翻页器（非无限滚动），每页 40 条，显示页码按钮和上一页/下一页。

#### Scenario: 翻页

- GIVEN 共 120 条符合条件的记录，当前第 1 页
- WHEN 点击第 2 页按钮
- THEN 列表更新为第 41-80 条，API 请求使用对应游标

#### Scenario: 最后一页禁用下一页

- GIVEN 当前为最后一页（next_cursor=null）
- WHEN 渲染翻页器
- THEN "下一页"按钮处于禁用状态

### Requirement: 复用 Timeline 组件

系统 SHALL 在全部动态页中复用 `TimelineDay` 和 `TimelineCard` 组件，不重复实现条目卡片 UI。

#### Scenario: 组件复用

- GIVEN 全部动态页条目列表
- WHEN 渲染
- THEN 使用与精选页完全相同的 TimelineCard Widget class，无独立实现
