# Go 开发规范

适用范围：`backend/` 目录下所有 Go 代码。

---

## 规则优先级

- 冲突时按以下顺序执行：`CLAUDE.md` > 本文档 > 通用社区惯例 > `design.md`
- 本文档中的“必须”是强约束；“建议”用于没有更强上下文时的默认选择

---

## 架构与分层

### 必须

- 依赖方向保持单向：`handler -> service -> repository/store`
- `handler` 负责 HTTP 参数解析、状态码映射、响应序列化，不直接访问 DB
- `service` 负责业务编排，不依赖 Gin、HTTP request/response 类型
- `repository/store` 负责持久化和外部存储细节，不向上泄露 SQL/驱动细节
- OpenAPI 是公开 API 的真实来源；修改端点、参数、响应 Schema 前，先更新 `openapi/openapi.yaml`
- Asynq handler 视为明确的边界层：负责 payload 解析、调用 service、返回可重试错误

### 建议

- 外部系统适配器按边界拆包，如 `ai/`、`fetcher/`、`scheduler/`，不要把跨边界逻辑混进 `service`
- 小项目允许先合并 `repository` 与 `store` 概念，但文件职责仍需清晰

---

## 错误处理

### 必须

- 返回错误时用 `fmt.Errorf("调用上下文: %w", err)` 保留调用链
- 同一错误路径禁止既记录日志又向上返回；日志归当前边界的最外层负责
- 跨层判断错误时优先使用 `errors.Is` / `errors.As`
- 可预期的业务错误定义在最靠近该语义的包中，不强制集中到 `service`
- 需要附带结构化信息时定义 typed error，例如 Provider 错误、参数校验错误、重试建议错误
- `handler` 层负责把领域错误映射成 HTTP 状态码，不向客户端暴露底层错误字符串
- 非初始化阶段禁止 `panic`
- 初始化阶段遇到不可恢复错误可以返回 error 由 `main()` 统一退出；仅在程序入口允许 `log.Fatal` / `os.Exit(1)`

### 建议

- 包级哨兵错误仅用于稳定语义，如 `ErrNotFound`、`ErrDuplicate`；包含动态字段的错误优先用结构体类型
- 保持错误信息面向排障，而不是面向终端用户文案

---

## 依赖注入

### 必须

- DB、Redis、Logger、HTTP Client、AI Provider 等外部依赖通过构造函数或显式参数传入
- 不使用包级全局可变状态承载业务依赖
- 接口定义在调用方包，服务于解耦和测试，不为“看起来抽象”而抽象

### 建议

- 仅 `main` / bootstrap 层允许设置全局 logger；业务层优先显式注入 `*zap.Logger`
- 若某依赖暂时只有一个实现，也可先直接依赖具体类型，等确有替换需求再抽接口

---

## Context 与并发

### 必须

- `context.Context` 始终作为函数第一个参数，命名为 `ctx`
- 所有 DB、Redis、HTTP、AI 调用都必须接收并传递 `ctx`
- 不把 request-scoped `ctx` 存入 struct
- 跨 goroutine 使用时传入派生后的 `ctx`，并明确退出条件
- 并发访问共享可变状态时必须显式同步，使用 `sync.Mutex`、channel 或其他可审计机制

### 建议

- 对外部调用显式设置超时或 deadline，不依赖无限等待
- 并发任务优先使用 `errgroup` 管理生命周期、错误聚合和取消
- 不在循环内直接启动 goroutine；确有需要时先复制循环变量并用 `errgroup` 或 worker pool 管理

---

## 代码风格

### 必须

- 优先早返回，先处理错误路径和边界条件，避免无意义嵌套
- 包名小写、无下划线、短且描述性
- 文件名使用小写加下划线
- 常量使用 `PascalCase`（导出）或 `camelCase`（未导出），不用 `ALL_CAPS`

### 建议

- 单方法接口可用 `-er` 后缀，多方法接口优先体现业务语义
- 函数保持短小；当一个函数同时承担校验、编排、持久化和响应组装时，应拆分职责

---

## 注释

### 必须

- 中文注释优先写“为什么”，不要重复代码字面含义
- 所有导出类型、函数、方法按 Go doc 风格提供注释，便于 `go doc` 和 IDE 展示
- 临时规避或已知问题使用 `TODO:`、`FIXME:`、`HACK:`，并写明原因或后续处理条件

### 建议

- 复杂并发、重试、幂等逻辑前补一行注释说明约束

---

## 日志与可观测性

### 必须

- 统一使用结构化日志
- 请求日志至少包含 `method`、`path`、`status`、`latency`
- 后台任务日志至少包含 `task_type`、`task_id`，必要时补 `source_id`、`item_id`、`daily_id`
- 禁止记录密钥、Token、完整请求体、完整 AI Prompt/响应等敏感信息

### 建议

- 错误日志同时记录边界上下文，避免只输出一条无上下文的 `err`

---

## Asynq 任务规范

### 必须

- handler 必须可重试、可重入，重复消费不能产生不可控副作用
- 任务 payload 结构保持稳定；修改 payload 时增加 version 或提供兼容解析
- 可恢复失败返回 error 交给 Asynq 重试；最终失败后的状态写回和错误记录要与 OpenSpec 保持一致
- 队列优先级、最大重试次数、超时等运行参数集中定义，避免散落硬编码

### 建议

- 任务入队前尽量完成参数校验，避免无效任务进入队列
- 需要幂等写入时优先依赖唯一索引、状态机或去重键，而不是只靠内存判断

---

## 测试

### 必须

- 业务逻辑优先写表驱动测试，`t.Run` 名称描述具体场景
- 真实 HTTP 交互使用 `httptest.NewServer`
- 集成测试放 `_integration_test.go`，加 `//go:build integration`
- 涉及 OpenAPI、游标分页、重试、幂等、状态流转的改动必须覆盖相应测试

### 建议

- 默认优先标准库断言；当复杂断言明显影响可读性时允许使用 `testify/require`
- 优先 fake / stub / test server，不引入重量级 mock 框架

---

## Lint 与格式化

### 必须

- 提交前运行格式化和静态检查，至少保证 `go fmt`、`goimports`、`golangci-lint` 通过

### 建议

- `golangci-lint` 至少启用：`errcheck`、`govet`、`ineffassign`、`staticcheck`、`gosec`、`goimports`
- 可按团队接受度补充 `revive`、`unused`、`bodyclose`

运行示例：`cd backend && golangci-lint run ./...`
