# 结构化日志（log/slog）

`log/slog`（Go 1.21）用标准库中的答案终结了十年之久的“该用哪个日志库？”
问题。一条日志记录携带消息、级别、时间，以及带类型的**键/值属性** ——
所以一行日志是可查询的数据，而不是你后来后悔为它写正则的句子。

真正重要的划分：**`Logger`** 是你调用的 API，**`Handler`** 决定每条
记录发生什么。格式、级别过滤、目标和富化都位于 handler 中，这就是为什么
把 JSON 换成文本 —— 或把生产输出换成内存中的测试捕获 —— 只需改一行。

## 1. Logger、handler、级别

```go
h := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
logger := slog.New(h)

logger.Info("server started", "port", 8080, "tls", true)
// time=… level=INFO msg="server started" port=8080 tls=true
```

该包自带两个 handler：`NewTextHandler`（类 logfmt，给人看）和
`NewJSONHandler`（给日志流水线）。四个级别是 `Debug`、`Info`、
`Warn`、`Error`，编号为 −4、0、4、8 —— 整数，所以自定义级别可以
插在它们之间。

**handler 会丢弃低于其级别的每条记录。** `slog1` 就是如此：钉在
`LevelWarn` 的 handler 会静默丢弃 `Info`，测试看到空输出。
没有任何错误；记录只是从未发生。

对于运行时可变的级别，使用 `slog.LevelVar`：

```go
var lvl slog.LevelVar          // 从 Info 开始
h := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: &lvl})
lvl.Set(slog.LevelDebug)       // 在运行中的进程里打开 debug
```

## 2. 属性与 `With`

属性有两种写法：

```go
logger.Info("done", "count", 3, "took", d)          // 交替的 k, v
logger.Info("done", slog.Int("count", 3), slog.Duration("took", d))  // 带类型
```

交替形式很方便但没有检查 —— 奇数个参数会产生一个 `!BADKEY` 条目，
而不是编译错误。带类型的辅助函数（`slog.String`、`Int`、`Bool`、
`Duration`、`Any`、`Group`）在重要代码中是更安全的选择。

`With` 会把属性附加到 logger 的**每一条**记录上：

```go
logger = logger.With("service", "api", "version", build)   // 注意这个赋值
```

`slog2` 是那个陷阱：`With` **返回一个新的 logger**，不会修改接收者。
调用 `logger.With(...)` 然后丢弃结果可以干净地编译，但不会多记录任何
东西。和 `strings.Replace` 或 `append` 形态相同 —— 在 Go 中，返回值的
方法是在告诉你一些事。

请求作用域的日志是这一点加上 `context`：在中间件中把派生 logger 放进
context，在处理器中取出它（`logingest7`）。

## 3. 编写 handler

`slog.Handler` 有四个方法：

```go
type Handler interface {
    Enabled(context.Context, Level) bool
    Handle(context.Context, Record) error
    WithAttrs([]Attr) Handler
    WithGroup(string) Handler
}
```

`slog3` 实现了其中有趣的那个 —— `Handle` —— 基于一个切片，这是测试中
在日志上做断言而无需解析文本的标准技巧：

```go
func (h MemHandler) Handle(_ context.Context, r slog.Record) error {
    *h.msgs = append(*h.msgs, r.Message)
    return nil
}
```

`Enabled` 会在记录构建*之前*被调用，这是让被禁用的日志开销低廉的机制：
它返回 false 时，参数根本不会被求值成属性。`WithAttrs` 和 `WithGroup`
必须返回携带额外状态的 handler —— 返回未改动的 `h`（如练习的桩代码所做）
对于测试捕获是可以的，对于真实 handler 则是错误的。

记录属性通过 `r.Attrs(func(a slog.Attr) bool { … })` 遍历。

## 4. 实践规则

- **在边界处记录，而不是到处记录。** 每个请求或每个任务一行，附带
  标识它的属性 —— 而不是每个函数一行。
- **永远不要既记录又返回同一个错误。** 选一个；调用者有你没有的上下文
  （`errors` 章节）。
- **键应当稳定且低基数**：`user_id`、`route`、`status`。自由格式的
  消息文本是给人看的；属性是给机器看的。
- **不要记录秘密。** 结构化输出很容易记录整个结构体 —— 包括其中的令牌。
  在必须脱敏的类型上实现 `LogValuer`：

```go
func (t Token) LogValue() slog.Value { return slog.StringValue("REDACTED") }
```

- **`slog.SetDefault(logger)`** 会把包级 `slog.Info` 和旧的 `log` 包
  路由到你的 handler —— 在 `main` 中设置一次即可。

## 常见陷阱

- **低于 handler 级别的记录会静默消失**（`slog1`）。
- **`With` 返回新的 logger** —— 要赋值（`slog2`）。
- **奇数个交替参数**会产生 `!BADKEY`，而不是错误。
- **对大型结构体使用 `slog.Any`** 会序列化整个结构体，包括秘密。
- **自定义 handler 必须并发安全** —— 多个 goroutine 会通过一个 handler
  记录日志。
- **先查询 `Enabled`**，所以在热路径中用 `if logger.Enabled(ctx, slog.LevelDebug)`
  守护昂贵的属性构建是值得的。

## 练习列表

- **slog1** —— 降低 handler 的级别，让 `Info` 记录得以保留。
- **slog2** —— 保留 `With` 返回的 logger。
- **slog3** —— 实现 `Handle`，在内存中捕获记录。

## 来源参考

- [Go 博客：使用 slog 进行结构化日志](https://go.dev/blog/slog) ——
  由它的作者讲述的设计
- [pkg.go.dev：log/slog](https://pkg.go.dev/log/slog) ·
  [slog.Handler](https://pkg.go.dev/log/slog#Handler) ·
  [LogValuer](https://pkg.go.dev/log/slog#LogValuer)
- [编写 slog Handler 指南](https://github.com/golang/example/blob/master/slog-handler-guide/README.md)

**下一篇：[reflection](../reflection/) →** —— `slog.Any` 和 `encoding/json`
如何检查一个从未被告知过的值。
