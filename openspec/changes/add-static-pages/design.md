# add-static-pages：设计文档

## 推荐方案

四个页面均为独立 StatelessWidget（无状态）或极简 StatefulWidget（Feedback 表单），无 Provider，数据硬编码在文件中。Feedback 表单提交使用独立 `FeedbackApi`，与其他页面解耦。

## 关键取舍

| 设计点 | 选择 | 理由 |
|---|---|---|
| Changelog 数据 | Dart List 常量硬编码 | 条目少，手动维护；不引入 CMS 或 JSON 文件解析 |
| Agent 页 Tab | DefaultTabController + TabBarView | Material 原生，无额外依赖 |
| 代码块复制 | `Clipboard.setData` + SnackBar 提示 | 系统 API，跨平台一致 |
| Feedback 后端存储 | 本 change 不决定（只实现 POST 调用） | 存储方案由 integration-ops 决定（可以是 Lark 表格或 MySQL） |

## About 页布局

```
┌──────────────────────────────────┐
│           AI HOT                 │  ← Hero 区（深色背景 + 标语）
│    你的 AI 行业资讯聚合站         │
├──────────────────────────────────┤
│ 项目介绍文字段落                  │
├──────────────────────────────────┤
│  [微信二维码]  [飞书二维码]       │  ← 联系方式卡片
└──────────────────────────────────┘
```

## Changelog 数据结构

```dart
// pages/changelog_page.dart
const _entries = [
  ChangelogEntry(
    date: '2026-05-09',
    time: '12:00',
    type: 'launch',      // launch | feature | fix | improvement
    description: '项目首次上线',
  ),
  // ...
];
```

时间线渲染：竖线 + 圆点 + 日期/时间 badge + 类型 badge（颜色区分）+ 描述文字。

## Agent 接入页 Tab 结构

| Tab | 内容 |
|---|---|
| Skill | 系统 Prompt 模板（说明如何让 AI Agent 使用本站） |
| RSS | 3 个 Feed 端点地址 + 使用说明 |
| REST API | 参数说明表 + curl 示例代码块 |

代码块组件：

```dart
class CodeBlock extends StatelessWidget {
  final String code;
  final String language;

  @override
  Widget build(BuildContext context) => Stack(children: [
    Container(
      decoration: BoxDecoration(color: AppColors.codeBg, borderRadius: ...),
      child: SelectableText(code, style: monospaceStyle),
    ),
    Positioned(top: 8, right: 8,
      child: IconButton(
        icon: const Icon(Icons.copy),
        onPressed: () {
          Clipboard.setData(ClipboardData(text: code));
          ScaffoldMessenger.of(context).showSnackBar(
            const SnackBar(content: Text('已复制')),
          );
        },
      ),
    ),
  ]);
}
```

## Feedback 表单

```dart
class FeedbackPage extends StatefulWidget { ... }

// 字段：
// - content: TextFormField（必填，最多 500 字）
// - contact: TextFormField（选填，邮箱或微信）
// - 提交按钮

// 提交后：
// - 成功：显示 SnackBar "感谢反馈！"，清空表单
// - 失败：显示 SnackBar "提交失败，请稍后重试"
```

## 数据流

```mermaid
sequenceDiagram
    participant User as 用户
    participant FP as FeedbackPage
    participant Api as FeedbackApi
    participant BE as POST /api/feedback

    User->>FP: 填写并点击提交
    FP->>FP: Form 校验
    FP->>Api: submit(content, contact)
    Api->>BE: POST {content, contact}
    BE-->>Api: 200 OK
    Api-->>FP: success
    FP->>User: SnackBar "感谢反馈！"
```

## 错误处理

- Feedback 提交网络错误：Dio 超时（10s）→ 显示失败 SnackBar，表单内容保留
- About 页二维码图片加载失败：显示默认占位图（不影响页面布局）

## 测试策略

- Widget test：Changelog 渲染条目数量正确
- Widget test：Agent 页 Tab 切换后显示对应内容
- Widget test：CodeBlock 点击复制按钮后 Clipboard 有内容（mock Clipboard）
- Widget test：Feedback 表单 content 为空时点击提交显示校验错误，不触发 API

## 兼容性

依赖 `add-flutter-shell` 完成后替换占位页面。
