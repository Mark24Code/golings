## safety1 — 用于读多写少状态的 RWMutex

```go
func (c *Counter) Inc()      { c.mu.Lock();  defer c.mu.Unlock();  c.n++ }
func (c *Counter) Value() int { c.mu.RLock(); defer c.mu.RUnlock(); return c.n }
```

**为什么可行**

- `sync.RWMutex` 有两把锁：`Lock`（写者，独占）和 `RLock`（读者，共享）。多个
  读者可以同时持有 `RLock`，但写者的 `Lock` 会等待所有读者结束。`Inc` 写，
  所以它获取写锁；`Value` 读，所以它获取开销更小的读锁。

**底层原理**

- 这把锁维护一个读者计数和两个信号量。等待中的写者会立即阻塞*新的*读者——通过
  把读者计数压成负数，然后只等待已经在里面的读者。这种写者优先机制正是阻止
  源源不断的读者让写者永远饿死的原因。

**常见错误**

- 递归地获取 `RLock`。如果一个读者持有 `RLock`，一个写者排在它后面，而这个
  读者再次获取 `RLock`，第二次获取就会排在写者后面，写者又排在第一次获取后面
  ——一段写成两次无害读取的死锁。`RLock` 和 `Lock` 都不可重入。

**关键细节：** 只有当读操作**大幅**多于写操作、且临界区长到足以产生影响时，
`RWMutex` 才划算——它跟踪的状态比普通 `Mutex` 更多，所以在短临界区里 `Mutex`
往往更快。用 `go test -bench` 测量，而不是想当然。这个练习还使用了 `wg.Go`
（Go 1.25），它把 `Add(1)`、`go` 和 `defer Done()` 合并成一次调用。

**另见：** sync1（普通互斥锁）· safety2（另一种答案 `sync.Map`）·
concurrent2（底层的竞态）· [safety 章节](../README.md)

**参考资料**

- src/sync/rwmutex.go: https://github.com/golang/go/blob/master/src/sync/rwmutex.go
- pkg.go.dev — sync.RWMutex: https://pkg.go.dev/sync#RWMutex ·
  WaitGroup.Go: https://pkg.go.dev/sync#WaitGroup.Go
- 竞态检测器: https://go.dev/doc/articles/race_detector
