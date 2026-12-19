## slog1 — handler 的级别过滤记录

```go
h := slog.NewTextHandler(w, &slog.HandlerOptions{Level: slog.LevelInfo})
slog.New(h).Info(msg)
```

**为什么可行**

- handler 会丢弃低于其最低级别的每条记录。钉在 `LevelWarn` 时，
  `Info` 调用根本不会产生输出 —— 没有错误，不写入任何东西。把它降到
  `LevelInfo` 就能让记录通过。

**底层原理**

- logger 在构建记录**之前**询问 `handler.Enabled(ctx, level)`，所以被
  过滤的调用会完全跳过属性构建。这正是让在生产代码中保留 `Debug` 调用
  开销低廉的原因。

**常见错误**

- 期望级别变更处处生效。级别属于*handler*，所以用不同 handler 构建的
  logger 会保留自己的级别。对于运行时可切换的级别，使用
  `*slog.LevelVar` —— 它在每次检查时都会被读取。

**关键细节：** 四个级别是 `Debug`、`Info`、`Warn`、`Error`，对应 −4、0、
4、8 —— 普通整数，所以自定义级别可以插在它们之间。`slog.SetDefault(logger)`
会把包级 `slog.Info` 和旧的 `log` 包路由到你的 handler。

**另见：** slog2（`With`）· slog3（自定义 handler）· logingest6 ·
[本章](../README.md)

**参考资料**

- pkg.go.dev — slog.HandlerOptions: https://pkg.go.dev/log/slog#HandlerOptions
- Go 博客 — 使用 slog 进行结构化日志: https://go.dev/blog/slog
