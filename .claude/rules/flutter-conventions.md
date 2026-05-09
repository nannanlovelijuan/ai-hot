# Flutter 开发规范

适用范围：`frontend/` 目录下所有 Dart / Flutter 代码。

---

## 规则优先级

- 冲突时按以下顺序执行：`CLAUDE.md` > 本文档 > 通用社区惯例 > `design.md`
- 本文档中的“必须”是强约束；“建议”用于没有更强上下文时的默认选择

---

## 命名约定

### 必须

- 文件使用 `snake_case.dart`
- 类、Widget、枚举使用 `PascalCase`
- 变量、函数、参数使用 `camelCase`
- 私有成员使用 `_camelCase`

### 建议

- 全局常量沿用 Dart 社区习惯，使用 `camelCase` 或历史兼容的 `kCamelCase`，项目内保持一致即可

---

## 目录与导入

### 必须

- UI、状态、API、模型按职责分目录，避免页面文件同时承载网络请求、数据解析和复杂状态
- `lib/` 内项目代码优先使用 `package:ai_hot/...` 导入
- 导入顺序为：`dart:`、`package:flutter/`、第三方 `package:`、项目内 `package:ai_hot/...`

### 建议

- 仅在同目录极近引用或测试辅助文件中使用相对路径导入
- 可在 `analysis_options.yaml` 中启用 `always_use_package_imports`

---

## Widget 结构

### 必须

- `build()` 中只做 UI 组装，不执行网络请求、状态写入或其他副作用
- 能加 `const` 的构造和字面量尽量加，减少无意义重建
- 仅在确有局部可变状态时使用 `StatefulWidget`

### 建议

- 当 `build()` 过长、层级过深或同一结构重复出现时，提取为独立 Widget、私有 builder 方法或局部子组件，选择最清晰的方式即可
- 跨页面可复用的视觉块优先抽成单独 Widget，而不是复制布局代码

---

## 状态管理

### 必须

- 跨页面或跨 Widget 的业务状态使用项目既定方案：`Provider + ChangeNotifier`
- Provider 只承载状态和状态变更，不持有 `BuildContext`，不直接操作弹窗、导航、SnackBar
- 页面级短生命周期 UI 状态（展开/收起、选中态、动画控制、表单临时值）放在局部 state
- Provider 不在 `build()` 中临时创建；创建与注入放在稳定的组件边界

### 建议

- 一个 Provider 负责一个明确职责，避免“全局大仓库”
- 一次性 UI 动作由页面在监听状态变化后触发，而不是把 UI 行为塞进 Provider

---

## 生命周期与副作用

### 必须

- 首次加载、路由入参驱动的数据请求放在 `initState`、路由回调或明确的事件入口中，不放在 `build()` 中反复触发
- `TextEditingController`、`ScrollController`、`FocusNode`、`AnimationController` 等对象使用后必须 `dispose`
- 跨 `await` 后访问 `BuildContext`、`setState`、路由跳转或展示 UI 前，必须确认组件仍然有效

### 建议

- 搜索、滚动分页、路由切换等高频触发副作用优先加 debounce / guard，避免重复请求

---

## 异步与错误处理

### 必须

- 在页面事件、Provider、API Client 等异步边界处理可预期失败，不让用户交互错误静默丢失
- API 错误通过明确状态字段向 UI 传递，例如 `_error`、`errorMessage`、`loadState`
- 禁止用 `print` 输出调试信息，使用 `debugPrint` 或日志封装

### 建议

- 不要无差别给所有 `async` 函数套 `try/catch`；只在能够恢复、转换或补充上下文的边界捕获异常
- 区分“用户可见失败”和“编程错误”；后者不要被静默吞掉

---

## API 客户端

### 必须

- 每个领域定义稳定的 API 抽象，例如 `ItemsApi`、`DailyApi`
- 真实实现与 Fixture/Stub 实现分离，调用方只依赖抽象
- Dio 超时、错误转换、基础 header 等策略集中配置，不散落在页面或 Provider 中

### 建议

- Fixture 是否启用由显式环境配置控制，例如 `--dart-define`，不要直接绑定 `kDebugMode`
- 网络层把底层异常转换成领域内可理解的错误，再交给 Provider 映射成 UI 状态

---

## 响应式与可访问性

### 必须

- 页面在移动端和桌面端都必须可用，避免写死宽高导致溢出
- 交互控件保持可点击、可聚焦，文本在常见缩放下不应大量截断或重叠
- 滚动容器嵌套时必须明确主滚动方向和约束，避免无界高度错误

### 建议

- 断点、间距、颜色、排版 token 统一收口到 theme / constants，而不是散落在页面文件
- 对关键交互控件保留语义标签和可访问描述

---

## 注释

### 必须

- 中文注释优先写“为什么”，不要逐行解释布局代码
- 公开 Widget、Provider、模型或 API 抽象应有一行职责说明
- `TODO:` 必须附原因或触发条件

---

## 测试

### 必须

- 影响状态流转、交互行为、路由参数、数据解析的改动必须有测试覆盖
- Widget test 覆盖核心交互：点击、输入、滚动触发、状态变化、错误显示
- 优先使用 Fixture / Fake API 验证 UI 与状态逻辑，而不是直接 mock Dio

### 建议

- Golden test 不是默认要求；仅对稳定、复用度高且视觉回归成本高的基础组件使用
- 模型解析、Provider 状态流转优先写单元测试，页面装配与交互写 Widget test

---

## Lint 与分析

### 必须

- 提交前至少保证 `dart format` 和 `flutter analyze` 通过

### 建议

- `analysis_options.yaml` 至少启用：`avoid_print`、`use_build_context_synchronously`、`prefer_const_constructors`、`prefer_const_literals_to_create_immutables`
- 可按项目需要补充 `always_use_package_imports`

运行示例：`cd frontend && flutter analyze`
