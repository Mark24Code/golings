## slog3 — 实现 Handler

```go
func (h MemHandler) Handle(_ context.Context, r slog.Record) error {
    *h.msgs = append(*h.msgs, r.Message)
    return nil
}
```

**为什么可行**

- `slog.Handler` 决定每条记录发生什么。`Handle` 接收 `slog.Record` ——
  消息、级别、时间、属性 —— 而这个实现把消息追加到切片，所以测试可以
  在日志上做断言而无需解析文本。

**底层原理**

- 该接口有四个方法：`Enabled`（最先调用，所以被禁用的级别零开销）、
  `Handle`，以及必须返回携带新增状态的 handler 的 `WithAttrs`/`WithGroup`。
  返回未改动的 `h` 对于测试捕获是可以的，对真实 handler 则是错误的。

**常见错误**

- 按值而不是按指针持有切片。`MemHandler` 是按值使用的，所以
  `msgs []string` 字段会追加到副本里 —— 和值接收者的 spy 是同一个陷阱
  （`mock1`）。`*[]string` 才是让记录变得可见的原因。

**关键细节：** handler 必须**并发安全** —— 多个 goroutine 会通过一个
handler 记录日志。这个测试替身并不安全，在单 goroutine 测试中可以接受，
在其他任何地方都需要互斥锁。属性通过
`r.Attrs(func(a slog.Attr) bool { ... })` 遍历。

**另见：** slog1 · slog2 · mock1（相同的捕获思路）· safety1 ·
[本章](../README.md)

**参考资料**

- pkg.go.dev — slog.Handler: https://pkg.go.dev/log/slog#Handler
- 编写 slog Handler 指南: https://github.com/golang/example/blob/master/slog-handler-guide/README.md
