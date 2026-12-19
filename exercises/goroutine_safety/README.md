# goroutine 安全性

学到系列的这一部分，你已经可以启动 goroutine、在它们之间传递值、同时等待多个
goroutine、保护共享状态，以及取消这一切。剩下的是纪律：决定*谁*可以访问某份
状态，以及*谁*有权关闭通道的规则。

这些规则之所以重要，是因为它们的失效模式极不均衡。一个未加保护的整数会给出一个
悄悄算错的数字。一个未加保护的映射会给出**连 `recover` 都无法捕获的致命错误**。
两个 goroutine 同时关闭同一个通道，会在竞争中落败的那个里引发 panic——而且往往
只在生产环境的高负载下才出现。本章是三个具体的所有权决策，每个都在
`go test -race` 下反复检验。

## 1. RWMutex：多读者，单写者

`sync.RWMutex` 把 `Lock` 分成了两种模式。`RLock` 可以同时被任意多个读者持有；
`Lock` 则对所有操作独占。对于读多写少的状态——比如每个请求都会读取、每分钟
重建一次的路由表——这把一个串行化点变成了一个共享点。

```go
type Counter struct {
    mu sync.RWMutex
    n  int
}

func (c *Counter) Inc()       { c.mu.Lock();  defer c.mu.Unlock();  c.n++ }
func (c *Counter) Value() int { c.mu.RLock(); defer c.mu.RUnlock(); return c.n }
```

在内部，这把锁维护一个读者计数和一个写者信号量。等待中的写者会立即阻塞*新的*
读者（通过把读者计数压成负数），然后只等待已经在里面的读者离开——所以源源不断
的读者不会让写者饿死。

这种写优先的设计有一个尖锐的角：**读锁不可重入**。如果一个读者获取了 `RLock`，
一个写者排在它后面，然后同一个读者再次获取 `RLock`，第二次获取就会排在写者
后面，而写者又排在第一次获取后面——一段看起来像两次无害读取的代码里出现了
三方死锁。

不要默认就伸手去拿 `RWMutex`。它比 `Mutex` 要维护更多状态，所以在临界区很短、
读写比例均衡的情况下，普通的 `Mutex` 更快。只有当读操作占绝对优势*并且*临界区
长到足以产生影响时再切换——切换前先用 `go test -bench` 测一测，别想当然。

## 2. sync.Map，以及它为何是一个小众工具

普通映射不适合并发使用，而且运行时不只是把它弄坏——它会检测到这种情况并杀死
进程：

```
fatal error: concurrent map writes
```

这不是 panic。不可恢复。映射的实现要跨多个字（桶、墓碑、计数、扩容状态）写入，
不能让它停留在半更新的状态，所以运行时会直接中止。

默认的修复方式是一个 `map` 加一把 `Mutex` 或 `RWMutex`——直观、有类型、而且快。
`sync.Map` 是专科选手：

```go
var m sync.Map
m.Store("api", 1)
v, ok := m.Load("api")     // (any, bool) — 把类型断言回来
id := v.(int)
```

在它自己的文档点名的两种场景下才用它：键只写一次而读很多次，或者互不相交的
goroutine 访问互不相交的键集合。它的实现正是为这些场景打造的——历史上是
无锁读映射加背后一把由互斥锁保护的脏映射，从 Go 1.24 起则是一个在混合负载下
扩展性更好的并发哈希前缀树。

代价是实打实的：键和值是 `any`，所以你失去了类型安全，还要付出装箱的内存分配；
`Range` 看到的是一份快照而不是一致视图；而且没有 `len`。用 `RWMutex` 保护的
泛型 `map[K]V` 通常是更好的默认选择；`safety2` 存在是为了让你知道当你真的选择
它时，`sync.Map` 能带来什么。

## 3. 通道所有权：所有者关闭，且只一次

关闭是关于**发送**的声明：“再也不会发送值了”。只有发送的 goroutine 才有资格
做出这个声明，所以：

> 拥有通道的 goroutine 负责关闭它——恰好一次。接收方永远不关闭。

打破这条规则，你会遇到两种 panic 之一——两个所有者竞争时得到
`close of closed channel`，而接收方在生产者脚下关闭通道时得到
`send on closed channel`。`safety3` 是第一种情况，并且被做成了确定性的：三个
工人遍历同一个通道，每个都去关闭它，意味着第二个会死掉。

结构性的修复方式是方向类型（direction types），来自 `channels` 章节。交给消费者
一个 `<-chan T`，关闭它就无法编译通过：

```go
func consume(in <-chan int) {   // 不能 close(in) — 只接收
    for v := range in { … }
}
```

当多个生产者共享一个输出时，没有谁单独拥有它——所以把所有权提升到一个等待所有
生产者的关闭者 goroutine，就像 fan-in 所做的那样：

```go
go func() { wg.Wait(); close(out) }()
```

而当*消费者*需要停止生产者时，不要从接收端关闭数据通道。关闭一个独立的
`done` 通道，或者取消一个 `context`，让所有者去做关闭。

## 4. 从构造上杜绝泄漏

你启动的每个 goroutine 都必须能回答“什么条件让它返回？”。以下三种方式可行：

- 它的输入通道被关闭（流水线阶段），
- 它在工作同时 `select` 监听 `ctx.Done()`（任何阻塞在 I/O 上的操作），
- 它完成一个有界的循环（一个处理固定批次任务的工人）。

其他任何情况都是泄漏：一个停驻的 goroutine 持有它的栈以及它引用的所有东西，
而且它永远不会出现在测试失败信息里。有两个工具能让泄漏显现出来——在测试前后
调用 `runtime.NumGoroutine()`，以及在 `TestMain` 中用 `go.uber.org/goleak`
做检查。`profiling` 章节的 goroutine profile 能显示运行中进程里的调用栈。

## 常见陷阱

- **`fatal error: concurrent map writes` 无法捕获。** 不能用 `recover`，没有
  优雅降级。给映射加锁，或者使用 `sync.Map`。
- **竞态检测器发现的是竞态，不是死锁或泄漏。** 不同工具各司其职：
  `-race`，然后是 goroutine 数量，再然后是 goroutine profile。
- **`RLock` 不可重入，`Lock` 也一样。**
- **复制一个持有互斥锁或 `sync.Map` 的结构体**，会悄悄给你两把互不相干的锁。
  `go vet` 能抓住其中明显的那些。
- **`sync.Map` 的零值即可用**，但 `Load` 返回 `any`——类型断言写错会在调用点
  引发 panic，而不是在 `Store` 处。
- **工人里的 `for range ch` 不是“把现有的读空”**；它会阻塞直到通道被关闭。
  一个监视没人关闭的通道的工人池永远无法结束。

## 练习列表

- **safety1** — 给一个被 100 个 goroutine 读写结构体加上 `sync.RWMutex`，并为
  每个方法选择 `Lock` 还是 `RLock`。
- **safety2** — 把在并发写入下崩溃的普通映射换成 `sync.Map`，并把值类型断言
  回来。
- **safety3** — 从只接收的工人里去掉 `close`，只留下所有者作为唯一的关闭者。

## 来源参考

- [Go 内存模型](https://go.dev/ref/mem)
- [竞态检测器](https://go.dev/doc/articles/race_detector)——`-race` 如何对内存
  插桩并解读它的报告
- [`src/sync/rwmutex.go`](https://github.com/golang/go/blob/master/src/sync/rwmutex.go)
  ——读者计数、写者优先，以及递归 RLock 死锁的注释
- [pkg.go.dev：sync.Map](https://pkg.go.dev/sync#Map)——它被设计用于的两种
  场景，用文档自己的话来说
- [Go 1.24 发行说明：sync.Map](https://go.dev/doc/go1.24#sync)——哈希前缀树
  重写
- [go.uber.org/goleak](https://pkg.go.dev/go.uber.org/goleak)——在 goroutine
  泄漏时让测试失败

**下一章：[synctest](../synctest/) →**——用确定性的方式测试这一切，
不靠 `time.Sleep`，也不会有不稳定的偶发失败。
