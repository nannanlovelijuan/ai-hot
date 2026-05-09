# AI HOT — Claude Code 项目说明

## 项目结构

```
ai-hot/
├── backend/          # Go 后端（Gin API + Asynq Worker）
├── frontend/         # Flutter 前端（Web / iOS / Android）
├── openapi/          # OpenAPI 3.1 合约（前后端共享真实来源）
├── scripts/          # SQL 初始化脚本
├── openspec/changes/ # 各功能 change 的设计文档和实现任务
└── .claude/rules/    # 开发规范（按需加载）
```

## 并行开发说明

本项目使用 `git worktree` 并行开发。各 change 的实现范围和任务见：

```
openspec/changes/<change-id>/tasks.md
```

各 change 的依赖关系和开发顺序见 `openspec/changes/` 目录。**Wave 0（`init-foundation`）必须先完成并合并到 main，Wave 1 的四个 worktree 才能开始。**

## 开发规范（按需加载）

处理后端代码时加载：

```
@.claude/rules/go-conventions.md
```

处理前端代码时加载：

```
@.claude/rules/flutter-conventions.md
```

## 关键约定

- **Commit message**：中文，遵循 `类型: 说明` 格式（feat / fix / docs / refactor / test / chore）
- **API 合约**：修改端点或 Schema 前先更新 `openapi/openapi.yaml`，保持前后端同步
- **错误处理**：Go 用哨兵错误（`errors.Is`），Flutter 用 Provider `_error` 字段传递
- **不写无来源的功能**：所有实现必须可追溯到对应 change 的 `specs/` 中的 requirement
