## sync1 — 用 sync.Mutex 保护状态

```go
type Counter struct {
    mu sync.Mutex
    n  int
}

func (c *Counter) Inc() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.n++
}
```

**为什么可行**

- `Lock` 阻塞直到没有其他 goroutine 持有该互斥锁，所以同一时间只有一个 goroutine
  运行 `c.n++`。因此 1000 次并发 `Inc` 调用总数恰好是 1000，`-race` 保持沉默。

**底层原理**

- `Mutex` 是一个状态字加一个信号量。无竞争的 `Lock` 是一次比较并交换，从不进入
  内核；失败者短暂自旋（持有者往往即将释放）然后停驻。如果一个等待者已经排队
  超过 1 ms，互斥锁会切换到*饥饿模式*，直接把所有权交给队首，所以没有 goroutine
  会被无限饿死。

**常见错误**

- 从一个会加锁的方法调用另一个会加锁的方法。`sync.Mutex` **不可重入**——第二次
  `Lock` 会与自己的 goroutine 死锁。把共享部分提取到一个假设锁已持有的未导出
  辅助函数中。

**关键细节：** 互斥锁保护的是**数据，不是代码**，所以让它紧挨着所保护的字段，
并在注释中点名字段。`Lock` 之后立即 `defer Unlock` 能覆盖每条返回路径和 panic。
绝不要复制持有互斥锁的结构体——副本有它自己的锁；`go vet` 能抓住大多数这类
问题。

**另见：** concurrent2（同样的修复，独立函数形式）· sync3（单字状态用原子）·
safety1（读多写少状态用 `RWMutex`）· [sync 章节](../README.md)

**参考资料**

- src/sync/mutex.go — 状态位、自旋、饥饿模式:
  https://github.com/golang/go/blob/master/src/sync/mutex.go
- Go 内存模型 — 锁: https://go.dev/ref/mem#locks
- pkg.go.dev — sync.Mutex: https://pkg.go.dev/sync#Mutex
