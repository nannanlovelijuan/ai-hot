# init-foundation：项目基础骨架

## 背景

AI HOT 是一个 AI 资讯聚合平台，计划采用 Flutter（三端）+ Go（后端）架构，并行开发四个功能轨道。在任何轨道开始前，必须建立共享基线：统一的目录结构、Go 模块路径、Flutter 包名、数据库 Schema、Docker Compose 环境，以及前后端都能依赖的 OpenAPI 合约。

## 目标

- 建立可编译的 Go 后端骨架（api + worker 两个入口）
- 建立可运行的 Flutter 前端骨架（web/iOS/Android 三端目标）
- 定义数据库三张核心表的完整 Schema（items / daily / sources）
- 输出 OpenAPI 3.1 YAML 合约，覆盖全部公开端点
- 提供 Docker Compose 本地开发环境（mysql + redis + asynqmon）
- 提供 Makefile 统一本地命令

## 非目标

- 不实现任何业务逻辑（handler 只返回 TODO 占位）
- 不实现 Flutter 页面内容（只有路由骨架）
- 不配置 CI/CD（留给 integration-ops）
- 不录入数据源

## 影响范围

- 新增 `backend/` 目录树及 Go module
- 新增 `frontend/` 目录树及 Flutter project
- 新增 `scripts/` SQL 文件
- 新增 `docker-compose.yml`、`.env.example`、`Makefile`
- 新增 `openapi/openapi.yaml`

## 成功标准

- `go build ./...` 在 `backend/` 下无错误
- `flutter analyze` 无错误
- `docker compose up -d` 可以启动 mysql + redis + asynqmon
- `openapi.yaml` 通过 `redocly lint` 校验
- 所有后续 Wave 1 worktree 可以在此基础上独立开发，不产生目录冲突
