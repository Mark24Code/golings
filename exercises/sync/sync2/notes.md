## sync2 — 用 sync.Once 恰好运行一次

```go
func (c *Config) Load() {
    c.once.Do(func() {
        c.loads++
    })
}
```

**为什么可行**

- `sync.Once` 的 `Do` **只在第一次**运行它的函数——之后每次调用（来自任何
  goroutine）都直接返回，不再运行。所以在 50 次并发 `Load()` 调用之后，
  `loads` 最终为 1。

**底层原理**

- `Once` 是一个 `done` 标志加一把互斥锁。`Do` 以对标志的**原子加载**开始，所以
  第一次调用之后它的开销比拿锁更小。如果标志未设置，慢路径会加锁、重新检查、
  运行 `f`，并在 `defer` 中设置标志。在运行中途到达的调用者会阻塞在那把互斥锁上
  直到首次运行完成，这就是为什么没人能观察到半初始化的值——普通的
  `if !inited { init() }` 无法保证这一点。

**常见错误**

- 把 `Once` 用于可能失败的工作。标志是在 `defer` 中设置的，所以 `f` 内部的
  panic 或错误**仍然会把它标记为完成**，永远不会重试。`Once` 的意思是“尝试过
  一次”。存储错误并做决定，或者自己管理重试。

**关键细节：** 零值即可使用，而 `Once` 在首次使用后绝不能被复制。当目的是产生
一个值而不是运行副作用时，优先使用 Go 1.21 的辅助函数：`sync.OnceValue(f)`
返回一个只计算一次并缓存的函数，`OnceFunc` 和 `OnceValues` 与之并列。

**另见：** sync1（底层的互斥锁）· di1（用构造函数注入代替惰性全局变量）·
[sync 章节](../README.md)

**参考资料**

- src/sync/once.go: https://github.com/golang/go/blob/master/src/sync/once.go
- pkg.go.dev — sync.Once: https://pkg.go.dev/sync#Once ·
  OnceValue: https://pkg.go.dev/sync#OnceValue
