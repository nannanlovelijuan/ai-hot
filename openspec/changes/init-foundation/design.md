# init-foundation：设计文档

## 推荐方案

单仓库（monorepo）平铺结构，`backend/` 和 `frontend/` 并列。不使用 pnpm workspace 或 Go workspace（两个子系统语言不同，没有共享依赖需要 workspace 管理）。OpenAPI 合约放在仓库根目录 `openapi/` 下，作为前后端共享的唯一真实来源。

## 关键取舍

| 选项 | 优点 | 缺点 | 决策 |
|---|---|---|---|
| 单仓库平铺 | 简单，worktree 间无需跨仓库协调 | 仓库稍大 | **选用** |
| 多仓库 | 完全独立 | worktree 并行开发时协调成本高 | 否 |
| OpenAPI YAML 作为合约 | 工具链成熟，前后端均可生成 client | 需维护同步 | **选用** |

## 目录结构

```
ai-hot/
├── openapi/
│   └── openapi.yaml          ← 所有 Wave 1+ worktree 的 API 真实来源
├── backend/
│   ├── go.mod                ← module github.com/yourusername/ai-hot/backend
│   ├── cmd/
│   │   ├── api/main.go       ← HTTP server 入口（TODO 占位）
│   │   └── worker/main.go    ← Worker 入口（TODO 占位）
│   ├── internal/
│   │   ├── handler/          ← 空目录，占位
│   │   ├── service/          ← 空目录，占位
│   │   ├── model/
│   │   │   ├── item.go       ← GORM Model
│   │   │   ├── daily.go
│   │   │   └── source.go
│   │   ├── ai/               ← 空目录，占位
│   │   ├── fetcher/          ← 空目录，占位
│   │   └── scheduler/        ← 空目录，占位
│   └── packages/
│       └── ai/               ← 空目录，占位
├── frontend/
│   ├── pubspec.yaml
│   ├── lib/
│   │   ├── main.dart
│   │   ├── api/              ← 空目录，占位
│   │   ├── models/           ← 空目录，占位
│   │   ├── pages/            ← 空目录，占位
│   │   ├── widgets/          ← 空目录，占位
│   │   ├── theme/            ← 空目录，占位
│   │   └── router.dart       ← 占位路由
│   ├── ios/
│   ├── android/
│   └── web/
├── scripts/
│   ├── init.sql              ← 三张表 + 索引
│   └── seed_sources.sql      ← 空文件占位，integration-ops 填写
├── docker-compose.yml
├── .env.example
└── Makefile
```

## 数据库 Schema 设计

三张表完整定义见 PLAN.md，此处补充关键设计决策：

- `items.id` 使用 UUID v4（`VARCHAR(36)`），而非自增 INT，方便分布式扩展
- `items.url` 设置 `UNIQUE` 约束，配合 INSERT IGNORE 实现去重
- `daily.date` 设置 `UNIQUE`，确保每天只有一条日报
- `items` 表的 `FULLTEXT INDEX ft_search (title, summary)` 支持 BOOLEAN MODE 搜索

## OpenAPI 合约设计

```yaml
# openapi/openapi.yaml 关键结构
openapi: "3.1.0"
info:
  title: AI HOT API
  version: "1.0.0"
paths:
  /api/public/items:     # GET，游标分页 + 搜索
  /api/public/daily:     # GET，最新日报
  /api/public/daily/{date}:  # GET，指定日期
  /api/public/dailies:   # GET，日报列表
  /api/img-proxy:        # GET，图片代理
  /api/feedback:         # POST，匿名反馈
components:
  schemas:
    Item:                # 完整字段定义
    DailyReport:         # 含 sections[]
    DailySection:
    Cursor:              # base64 游标结构说明
    ErrorResponse:
```

## 数据流

```mermaid
flowchart LR
    DB[(MySQL)] --> GORM[GORM Models\nbackend/internal/model/]
    GORM --> API[cmd/api\nGin Server]
    GORM --> Worker[cmd/worker\nAsynq Worker]
    API --> |OpenAPI 合约| Flutter[Flutter Frontend]
    Redis[(Redis)] --> API
    Redis --> Worker
```

## Docker Compose 服务

```yaml
services:
  mysql:
    image: mysql:8.0
    environment: { MYSQL_DATABASE: aihot, ... }
    volumes: [./scripts/init.sql:/docker-entrypoint-initdb.d/init.sql]
    ports: ["3306:3306"]
  redis:
    image: redis:7-alpine
    ports: ["6379:6379"]
  asynqmon:
    image: hibiken/asynqmon
    environment: { REDIS_ADDR: redis:6379 }
    ports: ["8081:8080"]
```

Wave 1 中 api / worker 两个服务暂不加入 compose（各 worktree 本地直接 `go run` 开发）。

## Makefile 命令

```makefile
dev-infra:   docker compose up -d mysql redis asynqmon
stop-infra:  docker compose down
migrate:     docker compose exec mysql mysql -u root -p aihot < scripts/init.sql
lint-api:    redocly lint openapi/openapi.yaml
go-build:    cd backend && go build ./...
flutter-analyze: cd frontend && flutter analyze
```

## 错误处理

本阶段无业务逻辑，只需确保骨架文件编译通过。

## 测试策略

- `go build ./...` 作为 CI 入口检查
- `flutter analyze` 零 error
- `redocly lint openapi/openapi.yaml` 零 error
- `docker compose up -d` 后 `docker compose ps` 全部 healthy

## 兼容性

首次建立，无兼容性要求。
