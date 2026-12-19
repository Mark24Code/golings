## slog2 — With 返回新的 logger

```go
logger := slog.New(slog.NewTextHandler(w, nil))
logger = logger.With("service", "api") // 保留结果
logger.Info(msg)                        // 出现 service=api
```

**为什么可行**

- `With` 不会修改接收者 —— 它返回一个**新的** logger，其 handler
  携带额外属性。丢弃返回值就一起丢弃了这些属性。

**底层原理**

- 在内部，`With` 调用 `handler.WithAttrs(...)`，后者返回一个持有预先
  格式化属性的 handler。这就是为什么在启动时调用一次 `With` 很便宜，
  而每行日志都调用则很昂贵：格式化只发生在 `With` 时，一次即可。

**常见错误**

- 单独写 `logger.With("service", "api")` 语句 —— 它能编译，会分配，
  但不改变任何东西。和没有赋值的 `strings.Replace` 或 `append` 属于
  同一类：返回值的方法是在告诉你一些事。

**关键细节：** 属性可以作为交替的键/值对给出，也可以使用带类型的辅助
函数（`slog.String`、`slog.Int`）。交替形式没有检查 —— 奇数个数会
产生 `!BADKEY` 条目，而不是编译错误。

**另见：** slog1（级别）· slog3（handler）· context3（请求作用域的
logger）· logingest6 · [本章](../README.md)

**参考资料**

- pkg.go.dev — slog.Logger.With: https://pkg.go.dev/log/slog#Logger.With
- Go 博客 — 使用 slog 进行结构化日志: https://go.dev/blog/slog
