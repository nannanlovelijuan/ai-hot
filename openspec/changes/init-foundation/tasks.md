# 实现任务

## 1. 基础设施与工程配置

- [ ] 1.1 创建 `.env.example`，包含 `DB_DSN`、`REDIS_URL`、`DEEPSEEK_API_KEY`、`FEISHU_WEBHOOK_URL`、`API_BASE_URL`、`IMG_PROXY_WHITELIST` 占位变量
  - 涉及文件：`.env.example`（新建）
  - 覆盖需求：`project-skeleton: 本地开发基础设施`
  - 验证：`cat .env.example` 确认变量列表完整，无实际密钥值

- [ ] 1.2 创建 `docker-compose.yml`，包含 mysql:8.0、redis:7-alpine、asynqmon 三个服务，mysql 挂载 `./scripts/init.sql` 到 `/docker-entrypoint-initdb.d/init.sql`，三服务均配置 healthcheck
  - 涉及文件：`docker-compose.yml`（新建）
  - 覆盖需求：`project-skeleton: 本地开发基础设施`
  - 验证：`docker compose up -d && docker compose ps` 三个容器均显示 `(healthy)`，MySQL 3306、Redis 6379、Asynqmon 8081 可连接

- [ ] 1.3 创建 `Makefile`，包含 `dev-infra`、`stop-infra`、`migrate`、`go-build`、`flutter-analyze`、`lint-api` 六个目标，`.PHONY` 声明全部目标
  - 涉及文件：`Makefile`（新建）
  - 覆盖需求：`project-skeleton: Makefile 统一入口`
  - 验证：`make dev-infra`（等效 `docker compose up -d mysql redis asynqmon` 无报错）；`make --dry-run lint-api` 输出 `redocly lint openapi/openapi.yaml`

## 2. 数据库 Schema

- [ ] 2.1 创建 `scripts/init.sql`，包含 items / daily / sources 三张表的完整 DDL：items 表含 UNIQUE(url) 和 FULLTEXT INDEX ft_search(title, summary)；daily 表含 UNIQUE(date)；sources 表含 type ENUM 和 JSON config 列；ENGINE=InnoDB，CHARSET=utf8mb4
  - 涉及文件：`scripts/init.sql`（新建）
  - 覆盖需求：`database-schema: items 表`、`database-schema: daily 表`、`database-schema: sources 表`
  - 验证：`docker compose up -d mysql && docker compose exec mysql mysql -u root -paihot aihot -e "SHOW TABLES;"` 输出 items、daily、sources；`SHOW INDEX FROM items WHERE Key_name='ft_search'` 返回 FULLTEXT 行；`INSERT IGNORE` 重复 URL 返回 affected rows=0

- [ ] 2.2 创建 `scripts/seed_sources.sql`，内容为空文件占位（integration-ops 阶段填写）
  - 涉及文件：`scripts/seed_sources.sql`（新建）
  - 覆盖需求：`project-skeleton: Go 后端骨架`（目录结构完整性）
  - 验证：`ls scripts/` 输出 init.sql 和 seed_sources.sql

- [ ] 2.3 初始化 Go module 并创建三个 GORM Model 文件（item.go、daily.go、source.go），字段 tag 与 init.sql 中列名一致，JSON 列使用 `datatypes.JSON` 类型
  - 涉及文件：`backend/go.mod`（新建）、`backend/internal/model/item.go`（新建）、`backend/internal/model/daily.go`（新建）、`backend/internal/model/source.go`（新建）
  - 覆盖需求：`database-schema: GORM Model 定义`
  - 验证：`cd backend && go build ./internal/model/...` 零错误；连接 MySQL 后调用 `db.AutoMigrate(&Item{}, &Daily{}, &Source{})` 返回 nil

## 3. Go 后端骨架

- [ ] 3.1 在 `backend/go.mod` 中声明 module 路径为 `github.com/yourusername/ai-hot/backend`，添加初始依赖：`gorm.io/gorm`、`gorm.io/driver/mysql`、`github.com/gin-gonic/gin`、`github.com/hibiken/asynq`、`github.com/gorm-io/datatypes`
  - 涉及文件：`backend/go.mod`（已在 2.3 创建，此步补充依赖）、`backend/go.sum`
  - 覆盖需求：`project-skeleton: Go 后端骨架`
  - 验证：`cd backend && go mod tidy` 无错误，`go.sum` 存在

- [ ] 3.2 创建 `backend/cmd/api/main.go`，内容为可编译的最小 Gin 服务器（仅监听端口，无任何路由），从环境变量读取 `PORT`（默认 8080）
  - 涉及文件：`backend/cmd/api/main.go`（新建）
  - 覆盖需求：`project-skeleton: Go 后端骨架`
  - 验证：`cd backend && go build ./cmd/api/...` 零错误

- [ ] 3.3 创建 `backend/cmd/worker/main.go`，内容为可编译的最小 Asynq Server 骨架（仅初始化 client/server，无任何 handler 注册），从环境变量读取 `REDIS_URL`
  - 涉及文件：`backend/cmd/worker/main.go`（新建）
  - 覆盖需求：`project-skeleton: Go 后端骨架`
  - 验证：`cd backend && go build ./cmd/worker/...` 零错误

- [ ] 3.4 创建 `backend/internal/` 下的空占位目录结构（handler、service、ai、fetcher、scheduler）和 `backend/packages/ai/` 空目录，各放一个 `.gitkeep` 文件
  - 涉及文件：`backend/internal/handler/.gitkeep`、`backend/internal/service/.gitkeep`、`backend/internal/ai/.gitkeep`、`backend/internal/fetcher/.gitkeep`、`backend/internal/scheduler/.gitkeep`、`backend/packages/ai/.gitkeep`（均新建）
  - 覆盖需求：`project-skeleton: Go 后端骨架`（目录结构完整，Wave 1 worktree 不产生冲突）
  - 验证：`find backend/internal backend/packages -name .gitkeep | wc -l` 输出 6

- [ ] 3.5 验证完整 Go 编译
  - 涉及文件：无需修改
  - 覆盖需求：`project-skeleton: Go 后端骨架`（Scenario: Go 骨架编译通过）
  - 验证：`cd backend && go build ./...` 退出码为 0

## 4. OpenAPI 合约

- [ ] 4.1 创建 `openapi/openapi.yaml`，声明 openapi: "3.1.0"，定义以下路径：`GET /api/public/items`（含 mode/category/since/q/take/cursor 查询参数）、`GET /api/public/daily`、`GET /api/public/daily/{date}`、`GET /api/public/dailies`、`GET /api/img-proxy`、`POST /api/feedback`、`GET /feed`、`GET /feed/all`、`GET /feed/daily`
  - 涉及文件：`openapi/openapi.yaml`（新建）
  - 覆盖需求：`api-contract: OpenAPI 3.1 文档`
  - 验证：`redocly lint openapi/openapi.yaml` 退出码为 0

- [ ] 4.2 在 `openapi.yaml` 的 `components/schemas` 中定义 `Item` Schema，required 字段包含 id、title、url、source_id、source_name、published_at、summary、category、score、is_selected、tags、media_urls、status；category 为 enum（ai-models/ai-products/industry/paper/tip）；tags 和 media_urls 为 array of string
  - 涉及文件：`openapi/openapi.yaml`
  - 覆盖需求：`api-contract: Item Schema 字段完整性`、`api-contract: Items 端点 Schema`
  - 验证：`redocly lint openapi/openapi.yaml` 零错误；手动检查 `components/schemas/Item.required` 包含全部 13 个必填字段

- [ ] 4.3 在 `openapi.yaml` 中定义 `DailyReport`、`DailySection`、`DailySectionItem` Schema；DailyReport.sections 为 array of $ref DailySection；DailySection 含 category、title、items（array of $ref DailySectionItem）字段
  - 涉及文件：`openapi/openapi.yaml`
  - 覆盖需求：`api-contract: Daily 端点 Schema`
  - 验证：`redocly lint openapi/openapi.yaml` 零错误；grep `DailySection` openapi/openapi.yaml 出现 category、title、items 字段定义

- [ ] 4.4 在 `openapi.yaml` 中定义 `ErrorResponse` Schema（含 error: string 和 code: string），并在所有端点的 400、403、429、500 响应中引用 `$ref: '#/components/schemas/ErrorResponse'`
  - 涉及文件：`openapi/openapi.yaml`
  - 覆盖需求：`api-contract: 错误响应 Schema`
  - 验证：`grep -c "ErrorResponse" openapi/openapi.yaml` 输出值 > 10（定义 + 各端点引用）；`redocly lint` 零错误

- [ ] 4.5 在 `openapi.yaml` 中定义 `ItemsResponse` Schema（含 items: array of $ref Item 和 next_cursor: string nullable）
  - 涉及文件：`openapi/openapi.yaml`
  - 覆盖需求：`api-contract: Items 端点 Schema`
  - 验证：`redocly lint openapi/openapi.yaml` 零错误；grep `next_cursor` openapi/openapi.yaml 存在且标注 nullable

## 5. Flutter 前端骨架

- [ ] 5.1 使用 `flutter create --org com.example --project-name ai_hot frontend` 初始化 Flutter 项目，确认 web/iOS/Android 三个 platform 目录存在
  - 涉及文件：`frontend/`（新建，flutter create 生成）
  - 覆盖需求：`project-skeleton: Flutter 前端骨架`
  - 验证：`ls frontend/ios frontend/android frontend/web` 三个目录均存在；`cat frontend/pubspec.yaml | grep name` 输出 `name: ai_hot`

- [ ] 5.2 在 `frontend/pubspec.yaml` 中添加依赖：go_router: ^14.0.0、provider: ^6.1.0、dio: ^5.4.0、shared_preferences: ^2.2.0、cached_network_image: ^3.3.0、intl: ^0.19.0，并运行 `flutter pub get`
  - 涉及文件：`frontend/pubspec.yaml`、`frontend/pubspec.lock`（新建/修改）
  - 覆盖需求：`project-skeleton: Flutter 前端骨架`
  - 验证：`cd frontend && flutter pub get` 零错误；`flutter pub deps` 中可见 go_router、provider

- [ ] 5.3 创建 `frontend/lib/router.dart` 占位文件（导出一个最小 GoRouter 实例，含 `/` 路由指向空 Widget），替换默认 main.dart 中的计数器 Demo，改为使用 MaterialApp.router + 该路由
  - 涉及文件：`frontend/lib/router.dart`（新建）、`frontend/lib/main.dart`（修改）
  - 覆盖需求：`project-skeleton: Flutter 前端骨架`
  - 验证：`cd frontend && flutter analyze` 零 error；`flutter build web --no-pub` 成功生成 `build/web/index.html`

- [ ] 5.4 创建 `frontend/lib/` 下的空占位目录（api、models、pages、widgets、theme），各放一个空 `.gitkeep`
  - 涉及文件：`frontend/lib/api/.gitkeep` 等（新建）
  - 覆盖需求：`project-skeleton: Flutter 前端骨架`（目录完整，Wave 2 worktree 不产生冲突）
  - 验证：`find frontend/lib -name .gitkeep | wc -l` 输出 5

## 6. 最终验证

- [ ] 6.1 执行全套验证命令确认成功标准全部达成
  - 涉及文件：无需修改
  - 覆盖需求：全部 specs 的成功标准
  - 验证：依次执行以下命令，每条退出码均为 0：
    1. `cd backend && go build ./...`
    2. `cd frontend && flutter analyze`
    3. `redocly lint openapi/openapi.yaml`
    4. `docker compose up -d && docker compose ps`（三个容器 healthy）
    5. `make dev-infra`（无报错）
