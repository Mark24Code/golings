## sync3 — 用 sync/atomic 实现无锁计数器

```go
var hits int64
atomic.AddInt64(&hits, 1)   // 原子递增
atomic.LoadInt64(&hits)     // 原子读取
```

**为什么可行**

- `atomic.AddInt64` 把读-加-写作为**一个不可分割的 CPU 操作**执行，所以 1000 次
  并发递增绝不会丢失更新——不需要互斥锁。

**底层原理**

- 它编译为 CPU 保证原子性的单条指令（x86 上的 `LOCK XADD`，arm64 上的
  `LDADD`）。没有队列也没有停驻，所以无竞争的原子操作代价与普通递增差不多。
  在重度竞争下，代价是核心之间的缓存行乒乓，而不是调度——这就是为什么非常热的
  计数器有时会被分片。

**常见错误**

- 对同一个变量混用原子访问和普通访问：一个 goroutine 里用
  `atomic.AddInt64(&hits,1)`，另一个里用 `hits++` 或裸读 `hits`，仍然是数据
  竞态。*每一次*访问都必须经过原子 API。优先使用 Go 1.19 的类型化包装
  （`var hits atomic.Int64`；`hits.Add(1)`、`hits.Load()`）——它们让非原子访问
  根本无法写出。

**关键细节：** 原子操作只覆盖**单字**操作——一个计数器、一个标志、一个指针。
一旦两个字段必须彼此保持一致，就没有指令能同时更新两者，你需要互斥锁。
`atomic.Pointer[T]` 支持按指针整体替换结构体，这通常是读多写少的配置的发布方式。

**另见：** sync1（不变量跨越字段时用互斥锁）· concurrent2（正在修复的竞态）·
safety3（工人中的 `atomic.Int64`）· [sync 章节](../README.md)

**参考资料**

- pkg.go.dev — sync/atomic: https://pkg.go.dev/sync/atomic ·
  atomic.Int64: https://pkg.go.dev/sync/atomic#Int64
- Go 内存模型 — 原子操作: https://go.dev/ref/mem#atomic
- Go by Example — 原子计数器: https://gobyexample.com/atomic-counters
