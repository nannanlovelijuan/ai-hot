# Go 开发规范

适用范围：`backend/` 目录下所有 Go 代码。

---

## 错误处理

- 用 `fmt.Errorf("调用上下文: %w", err)` 包装错误，保留调用链
- 同一位置禁止既 log 又 return error——log 归调用方或顶层 handler 负责
- 不可恢复的初始化失败（如缺少环境变量）用 `log.Fatal` 或 `os.Exit(1)`，其余禁止 panic
- 域级哨兵错误定义在 service 包，命名以 `Err` 开头：

```go
var ErrNotFound  = errors.New("not found")
var ErrDuplicate = errors.New("duplicate")
```

handler 层用 `errors.Is` 判断后映射 HTTP 状态码，不向调用方暴露底层错误字符串。

---

## 依赖注入

- DB、Redis、Logger、AI Provider 等外部依赖通过构造函数参数传入，不使用包级全局变量
- 唯一例外：`zap.ReplaceGlobals` 在 `main()` 初始化后可用 `zap.L()` 全局访问
- 接口定义在调用方包（依赖倒置），不在实现包定义接口

---

## 代码风格

- 早返回：错误路径先处理，正常路径不嵌套

```go
// ✅
if err != nil {
    return fmt.Errorf("...: %w", err)
}
// 正常逻辑继续

// ❌
if err == nil {
    // 正常逻辑深度嵌套
}
```

- `context.Context` 始终作为函数第一个参数，命名为 `ctx`
- 不在循环内创建 goroutine（除非用 `errgroup` 明确管理）
- 并发访问共享状态用 `sync.Mutex` 或 channel，不用裸指针

---

## 命名

- 包名：小写，无下划线，短且描述性（`handler`、`service`、`fetcher`）
- 文件名：小写加下划线（`items_api.go`、`rss_fetcher.go`）
- 接口名：行为名词，单方法接口用 `-er` 后缀（`Fetcher`、`Provider`）
- 常量：`PascalCase`（导出）或 `camelCase`（未导出），不用 `ALL_CAPS`

---

## 注释

- 中文注释，只写 **为什么**，不写 **是什么**（代码本身已说明）
- 导出的类型和函数必须有注释（golangci-lint `godot` 检查句号结尾）
- 临时规避/已知问题加 `// FIXME:` 或 `// HACK:` 前缀并说明原因

---

## 测试

- 使用表驱动测试（`t.Run`），每个 case 命名描述场景而非编号
- HTTP 外部依赖用 `httptest.NewServer` mock，不用第三方 mock 库
- 集成测试（需真实 DB）放 `_integration_test.go` 文件，加 `//go:build integration` 构建标签
- 断言用标准库 `t.Errorf`，不引入 testify（保持依赖简洁）

---

## Lint 配置（`.golangci.yml`）

启用 linter：`errcheck`、`govet`、`ineffassign`、`staticcheck`、`gosec`、`goimports`

不启用：`gocyclo`（循环复杂度）、`godot`（句号约束）、`wsl`（空行风格）

运行：`cd backend && golangci-lint run ./...`
