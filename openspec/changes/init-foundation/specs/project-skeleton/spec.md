# 项目骨架 规格变更

## ADDED Requirements

### Requirement: Go 后端骨架

系统 SHALL 包含可编译的 Go 后端骨架，module 路径为 `github.com/yourusername/ai-hot/backend`。

#### Scenario: Go 骨架编译通过

- GIVEN `backend/` 目录已初始化
- WHEN 执行 `cd backend && go build ./...`
- THEN 命令退出码为 0，无任何编译错误

### Requirement: Flutter 前端骨架

系统 SHALL 包含可分析的 Flutter 前端骨架，package name 为 `ai_hot`，支持 web / iOS / Android 三个 platform target。

#### Scenario: Flutter 静态分析通过

- GIVEN `frontend/` 目录已初始化
- WHEN 执行 `cd frontend && flutter analyze`
- THEN 命令退出码为 0，无任何 error 级别问题

### Requirement: 本地开发基础设施

系统 SHALL 提供 Docker Compose 文件，包含 mysql、redis、asynqmon 三个服务。

#### Scenario: 基础设施启动

- GIVEN `docker-compose.yml` 存在，`.env` 已从 `.env.example` 复制并填写
- WHEN 执行 `docker compose up -d`
- THEN 所有容器进入 healthy 状态，MySQL 监听 3306，Redis 监听 6379，Asynqmon 监听 8081

### Requirement: Makefile 统一入口

系统 SHALL 提供 Makefile，包含 `dev-infra`、`stop-infra`、`migrate`、`go-build`、`flutter-analyze`、`lint-api` 六个目标。

#### Scenario: make dev-infra

- GIVEN Docker Compose 配置正确
- WHEN 执行 `make dev-infra`
- THEN 等效于 `docker compose up -d mysql redis asynqmon`
