# 同步原语

“通过通信来共享内存”这条建议很好，但有些状态确实是共享的。一个计数器、一个
缓存、一个连接池、一个被每个请求读取的配置结构体：通过通道传递它们意味着把每次
访问都路由给一个所有者 goroutine，这通常比问题本身应得的机械结构更多。对于这些
情况，`sync` 和 `sync/atomic` 包让多个 goroutine 能安全地访问同一块内存。

这里的三个工具覆盖了整个范围。`sync.Mutex` 表示*一次一个 goroutine*。
`sync.Once` 表示*这恰好运行一次，其他所有人等它完成*。原子操作表示*这单个字
不可分割地更新，完全不用加锁*。根据状态的形态来选择，而不是凭喜好。

## 1. 互斥锁到底是什么

`sync.Mutex` 是两个词：一个状态位域和一个信号量。无竞争路径从不进入内核——
`Lock` 是对状态字的一次比较并交换，`Unlock` 是一次原子加法。这就是为什么围绕
几条指令的互斥锁很便宜。

当 CAS 失败时，失败者会短暂自旋（在多核上这是真正的优化：持有者往往即将释放），
然后停驻在信号量上。`Unlock` 唤醒一个等待者。如果某个等待者已经排队超过
**1 ms**，互斥锁会翻转到*饥饿模式*，直接把所有权交给队首，而不是让刚到达的
goroutine 插队。这限定了尾部延迟——一个 goroutine 不会被热循环无限饿死。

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

由实现引出的三个习惯：

- **互斥锁紧挨着它所保护的字段**，放在结构体的最前面，最好加一条注释说明它覆盖
  什么。互斥锁保护的是数据，不是代码，而代码无法告诉你它保护的是哪些数据。
- **`Lock` 之后紧接着 `defer Unlock`。** 每条返回路径、每次 panic 都会解锁。
  现在 `defer` 的代价已可忽略不计。
- **`Mutex` 不可重入。** 锁定一个你已经持有的互斥锁会死锁——运行时根本不知道
  所有者是谁。一个会加锁的方法绝不能调用另一个会加锁的方法；改为提取一个假设
  锁已持有的未导出 `…Locked` 辅助函数。

## 2. `Once`：恰好一次，且所有人都看到结果

```go
type Config struct {
    once sync.Once
    data map[string]string
}

func (c *Config) Load() {
    c.once.Do(c.load)   // 50 个调用者，一次加载
}
```

`Once` 是一个 `done` 标志加一把互斥锁。`Do` 以对标志的**原子加载**开始——这就是
第一次调用之后的全部开销，比拿锁更便宜。如果标志未设置，慢路径会拿互斥锁、重新
检查标志、运行 `f`，并在 `defer` 中设置标志。

由此得出两个行为，它们恰好是惰性初始化所需要的：

- 在首次运行期间到达的调用者会**阻塞直到它完成**。没人会看到半构建的值，而天真
  的 `if !inited { init() }` 无法保证这一点。
- 标志是在 `defer` 中设置的，所以 **`f` 内部发生 panic 仍然会把它标记为完成**。
  `Once` 的意思是“尝试过一次”，而不是“成功过一次”。如果该工作可能失败并且
  应该重试，那 `Once` 就是错误的工具——存储错误并自行决定，或者使用你自己控制
  的互斥锁。

从 Go 1.21 起，当目的是产生一个值时还有类型化的辅助函数：`sync.OnceValue(f)`
返回一个只计算 `f` 一次并返回缓存结果的函数；`sync.OnceFunc` 和
`sync.OnceValues` 补充了其余部分。

## 3. 原子操作：完全不用锁

`sync/atomic` 暴露 CPU 已经保证不可分割的单条指令——对单个字的加载、存储、加法、
交换、比较并交换。没有队列也没有停驻，所以一次原子加法的代价大约相当于普通递增
加上缓存行竞争。

优先使用 Go 1.19 引入的**类型化**包装：

```go
var hits atomic.Int64

hits.Add(1)
n := hits.Load()
```

它们在两个方面胜过旧的 `atomic.AddInt64(&hits, 1)` 函数：变量不会意外被非原子地
读取（`hits` 没有可用的原始值），而且类型本身即文档。`atomic.Value` 和泛型的
`atomic.Pointer[T]` 支持按指针整体替换结构体。

限制在于字。一个原子操作保护*一个*变量；它无法让两个字段彼此保持一致。一旦你
的不变量跨越两个字段——“`len` 和 `cap` 必须一致”、“映射和计数必须匹配”——
你就需要互斥锁，因为没有 CPU 指令能同时更新两者。

## 4. 在它们之间选择

| 状态 | 工具 | 原因 |
|---|---|---|
| 一个整数或标志 | `atomic.Int64`、`atomic.Bool` | 无锁，不停驻 |
| 整个替换的一个指针 | `atomic.Pointer[T]` | 读者永不阻塞 |
| 带不变量的两个或更多字段 | `sync.Mutex` | 只有锁能跨越字段 |
| 读多写少 | `sync.RWMutex` | 参见 `goroutine_safety` |
| 一次性初始化 | `sync.Once` / `OnceValue` | 阻塞蜂拥而来的调用，只运行一次 |
| 从生产者交给消费者的值 | 通道 | 所有权转移；没有共享 |

以及让这一切可验证的规则：**用 `-race` 运行并发测试**。`mise run test` 就是
这么做的。检测器监视实际的内存访问，所以它能发现你没想过的竞态——而且它对正确
加锁的代码保持沉默，这是你得到的“锁在正确位置”的唯一证明。

## 常见陷阱

- **绝不要复制包含互斥锁的值。** `c := *counter` 会连同它当时所处的状态一起复制
  锁。传指针；`go vet` 会标记大多数复制。
- **零值的 `Mutex`、`Once`、`RWMutex` 和类型化原子都已就绪。** 不需要构造函数，
  不需要 `New`。但一旦使用，就不能再移动它们。
- **竞态检测器只能看到运行到的代码。** 一次绿色的 `-race` 运行不能证明测试从未
  走到的路径没有问题。
- **有竞争的原子操作不是免费的。** 一万个 goroutine 猛敲同一个 `atomic.Int64`
  会在核心之间来回弹跳一条缓存行；分片计数器之所以存在是有原因的。
- **在通道发送或 HTTP 调用周围加锁**会持有锁数毫秒并串行化一切。在锁内计算，
  在锁外做 I/O。

## 练习列表

- **sync1** — 用 `sync.Mutex` 保护结构体字段，`Lock`/`defer Unlock`，看着
  `-race` 安静下来。
- **sync2** — 用 `sync.Once` 让惰性初始化在 50 个并发调用者下恰好发生一次。
- **sync3** — 用原子递增替换 `n++`，看到单个字完全不需要锁。

## 来源参考

- [Go 内存模型](https://go.dev/ref/mem)——让这一切有效的 happens-before 边
  `Unlock`→`Lock` 和 `Do`→`Do`
- [`src/sync/mutex.go`](https://github.com/golang/go/blob/master/src/sync/mutex.go)
  ——状态位、自旋，以及 1 ms 的饥饿阈值
- [`src/sync/once.go`](https://github.com/golang/go/blob/master/src/sync/once.go)
  ——原子快速路径和在 `defer` 中设置的标志
- [pkg.go.dev：sync](https://pkg.go.dev/sync) ·
  [sync/atomic](https://pkg.go.dev/sync/atomic) ·
  [`OnceValue`](https://pkg.go.dev/sync#OnceValue)
- [竞态检测器](https://go.dev/doc/articles/race_detector)

**下一章：[context](../context/) →**——跨越 goroutine 和 API 边界的取消，
让工作本身停止，而不是仅仅被忽略。
