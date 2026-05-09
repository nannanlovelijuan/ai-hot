# Flutter 开发规范

适用范围：`frontend/` 目录下所有 Dart/Flutter 代码。

---

## 命名约定

| 类型 | 规范 | 示例 |
|---|---|---|
| 文件 | `snake_case.dart` | `timeline_card.dart` |
| 类 / Widget | `PascalCase` | `TimelineCard` |
| 变量 / 函数 | `camelCase` | `loadMore()` |
| 常量 | `kCamelCase` | `kDefaultTimeout` |
| 私有成员 | `_camelCase` | `_isLoading` |

---

## Widget 结构

- `build()` 方法超过 **80 行**，或同一结构出现 **2 次以上**，提取为独立 Widget 类（不是私有方法）
- 优先 `StatelessWidget`，有局部状态才用 `StatefulWidget`
- 所有能加 `const` 的构造函数必须加（lint 强制）
- 禁止在 `build()` 方法中执行业务逻辑（网络请求、状态写入）

---

## 状态管理

| 状态类型 | 方案 |
|---|---|
| 跨页面 / 跨 Widget 的业务状态 | `Provider (ChangeNotifier)` |
| 单 Widget 内的 UI 状态（展开/收起、表单、动画） | `StatefulWidget` 局部 state |
| 一次性触发（弹窗、导航） | 直接在事件回调中调用，不进 Provider |

Provider 中只放数据和操作数据的方法，不放 UI 逻辑（不引用 BuildContext）。

---

## 异步与错误处理

- 所有 `async` 函数用 `try/catch` 捕获异常，不让异常冒泡到 Widget tree
- 跨 `await` 后使用 BuildContext 必须检查 `if (!mounted) return`
- API 错误通过 Provider 的 `_error` 字段传递，页面监听后显示 SnackBar 或内联 error Widget
- 禁止用 `print` 输出调试信息（lint 检查），改用 `debugPrint` 或移除

```dart
// ✅
try {
  final items = await _api.fetchItems();
  _items = items;
} catch (e) {
  _error = e.toString();
} finally {
  _isLoading = false;
  notifyListeners();
}

// ❌ 异常冒泡 + 跨 async 使用 context（未检查 mounted）
final items = await _api.fetchItems();
ScaffoldMessenger.of(context).showSnackBar(...);
```

---

## API 客户端模式

- 每个领域定义抽象类（`ItemsApi`、`DailyApi`），至少两个实现：`Real*`（Dio）和 `Fixture*`（本地 JSON）
- Dio 统一设置 10 秒超时，错误统一包装为域级异常后抛出
- `kDebugMode` 为 true 时自动使用 Fixture 实现，不需要手动切换

```dart
abstract class ItemsApi {
  Future<ItemsResponse> fetchItems({String? category, String? cursor});
}
```

---

## 注释

- 中文注释，只写 **为什么**，不写 **是什么**
- 公开 Widget 和 Provider 类必须有一行中文说明其职责
- `// TODO:` 注释必须附上原因，不写裸 `// TODO`

---

## 导入顺序

1. `dart:` 标准库
2. `package:flutter/`
3. 第三方 `package:`
4. 相对路径导入（`../`、`./`）

各组之间空一行，`dart fix --apply` 可自动排序。

---

## 测试

- Widget test 覆盖所有交互行为（点击、滚动触发、状态变化）
- 使用 Fixture API 实现，不 mock Dio
- 断言用 `expect(find.xxx, findsOneWidget)` 等 Flutter 内置 matcher
- 不写 golden test（截图比对对 CI 环境敏感，维护成本高）

---

## Lint 配置（`analysis_options.yaml`）

```yaml
include: package:flutter_lints/flutter.yaml

linter:
  rules:
    prefer_const_constructors: true
    prefer_const_literals_to_create_immutables: true
    avoid_print: true
    use_build_context_synchronously: true
    prefer_single_quotes: true
```

运行：`cd frontend && flutter analyze`
