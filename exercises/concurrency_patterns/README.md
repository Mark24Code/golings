# 并发模式

Goroutine、通道、`select` 和 `context` 是四个很小的部件，而几乎所有的 Go 并发
都是它们的三种编排方式：把工作分摊给 N 个 worker（**worker 池**），把 N 条流
汇聚成一条（**fan-in**），以及把各自转换一条流的阶段串联起来（**流水线**）。

它们共享同一个骨架——一个遍历输入通道、向输出通道发送值、并关闭自己所拥有通道的
goroutine——所以有趣的部分从来不是这些机制本身，而是每种编排都必须回答的两个问题：
*谁负责关闭输出*，以及*当消费者提前停止时会发生什么*。

## 1. Worker 池：有界并行

```mermaid
flowchart LR
  I["输入"] --> J(["jobs 通道"])
  J --> W1["worker 1"]
  J --> W2["worker 2"]
  J --> W3["worker 3"]
  W1 --> R(["results 通道"])
  W2 --> R
  W3 --> R
  R --> C["收集"]
```

```ascii
inputs -> jobs -+-> worker 1 -+-> results -> collect
    (1 chan)    +-> worker 2 -+   (buffered)
                +-> worker 3 -+
```

一个 `jobs` 通道，N 个遍历它的 goroutine，一个 `results` 通道。通道免费完成了
负载均衡：提前完成任务的 worker 会回来领取下一个任务，因此一个慢任务不会让其他
worker 空等——不需要任务分配、不需要工作窃取、不需要协商规模。

```go
for i := 0; i < workers; i++ {
    wg.Add(1)
    go func() {
        defer wg.Done()
        for j := range jobs {        // 当 jobs 关闭时结束
            results <- j * j
        }
    }()
}
go func() { for _, n := range inputs { jobs <- n }; close(jobs) }()

wg.Wait()        // 所有 worker 都已返回……
close(results)   // ……所以再没有 worker 能向 results 发送
```

底部的顺序就是这个模式的全部。`close(jobs)` 结束了每个 worker 中的 `range`；
`wg.Wait()` 证明不会再有 worker 发送；只有这时 `close(results)` 才安全。提前关闭
它，某个 worker 向已关闭的通道发送时就会 panic。

N 是一个真正的决策。对于 CPU 密集型工作，`runtime.GOMAXPROCS(0)` 是合理的默认值
——比核心数更多的 goroutine 只会增加调度开销。对于 I/O 密集型工作，N 是**你所
调用对象上的并发上限**：正是它让你在调用一个只能容忍 50 个连接的服务时，避免
打开 10 000 个套接字。池是背压，而不是速度。

`concpat1` 把 `results` 缓冲到 `len(inputs)`，这样收集可以放在 `wg.Wait()` 之后
进行。这对有界批次没问题；对于流，你应当改为并发收集，并由一个单独的 goroutine
关闭 `results`——见 fan-in。

## 2. Fan-in：多个生产者，一个通道

```mermaid
flowchart LR
  A(["chan A"]) --> O(["out"])
  B(["chan B"]) --> O
  C(["chan C"]) --> O
  O --> D["range out"]
```

```ascii
chan A -+
chan B -+-> out -> range out
chan C -+
```

每个输入通道对应一个 goroutine，将值复制到共享的 `out`。问题在于关闭它：每个复制者
知道*自己的*输入何时结束，却没人知道最后一个何时结束。一个 `WaitGroup` 加上一个
负责关闭的 goroutine 就能回答这个问题：

```go
func merge(chans ...<-chan int) <-chan int {
    out := make(chan int)
    var wg sync.WaitGroup

    for _, c := range chans {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for v := range c { out <- v }
        }()
    }
    go func() { wg.Wait(); close(out) }()   // 关闭者，不是调用者

    return out
}
```

负责关闭的必须是单独的 goroutine：`merge` 必须立即返回 `out`，好让调用者开始接收
，而 `wg.Wait()` 在调用者排空这些发送之前无法完成。还要注意返回类型——`<-chan int`
，只接收。创建通道的函数拥有它，返回受限类型让调用者无法关闭它。

输出顺序**不是**输入顺序，也永远不会是：三个复制者在竞争，而就绪通道之间的
`select` 按设计就是随机的。如果顺序重要，fan-in 就是错误的结构——给结果加上索引
再排序，就像 `concpat1` 的测试那样。

## 3. 流水线：由通道连接的各个阶段

```mermaid
flowchart LR
  G["生成"] --> D["翻倍"] --> F["过滤"] --> C["收集"]
```

```ascii
generate -> double -> filter -> collect
```

每个阶段都是一个接收只接收通道、返回只接收通道的函数，并运行一个遍历其输入、发送
转换后的值、在退出时关闭输出的 goroutine：

```go
func double(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)          // 这个阶段拥有 out；只关闭它一次
        for v := range in {
            out <- v * 2
        }
    }()
    return out
}
```

因为每个阶段关闭自己的输出，关闭会级联：生成器结束，`double` 中的 `range` 结束，
`double` 关闭，关闭过程随即传播到收集者，无需任何协调。组合只是嵌套——
`double(generate(1,2,3))`——而无缓冲通道让每个阶段只能以下一阶段的消费速度运行，
这是你免费获得的背压。

## 4. 三者共有的泄漏

上面的每个模式都假定消费者一直排空到结束。如果提前停止，生产者仍会停在一个无人
接收的发送上：

```go
for v := range double(generate(nums...)) {
    if v > 4 { break }   // ← 该阶段的 goroutine 现在永远阻塞了
}
```

这就是*那个* Go goroutine 泄漏。什么都不会崩溃，什么都不会被报告；这个 goroutine
、它的栈以及它引用的所有东西会在进程的整个生命周期中一直存活。修复办法是一个每个
阶段都在其上 select 的取消通道——而这正是 `context`：

```go
func double(ctx context.Context, in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        defer close(out)
        for v := range in {
            select {
            case out <- v * 2:
            case <-ctx.Done():
                return          // 消费者放弃了；展开退出
            }
        }
    }()
    return out
}
```

在每个阶段接收一个 `ctx`，并在调用者中 `defer cancel()`，当消费者离开时整条流水线
都会展开退出。对于任何 worker 的错误都应取消其余 worker 的池，`golang.org/x/sync/errgroup`
把组、上下文和第一个错误打包在一起。

## 常见陷阱

- **由拥有输出的人关闭输出，且只关闭一次。** 生产者关闭；消费者从不关闭。有方向的
  返回类型（`<-chan T`）让这成为编译错误，而不只是一条规则。
- **在 `wg.Wait()` 之前 `close(results)`** 会一有落单者发送就 panic。
- **无缓冲阶段给你背压；有缓冲的会掩盖它。** 用缓冲区吸收突发流量，而不是让慢阶段
  看起来很快。
- **遍历一个不是你创建的输入没问题；关闭它不行。**
- **没有取消的流水线是一颗等待第一次 `break` 的泄漏定时炸弹**——包括你还没写的、
  调用者错误路径中的那个 `break`。
- **`wg.Add` 始终放在 goroutine 外面**（或者使用 `wg.Go`，Go 1.25）。

## 练习列表

- **concpat1** — worker 池：实现 worker，让 N 个 goroutine 排空一个 jobs 通道，
  并理解为什么 `close(results)` 必须在 `wg.Wait()` 之后。
- **concpat2** — fan-in：把多个通道合并成一个，并配一个等待所有复制者的关闭
  goroutine。
- **concpat3** — 流水线：写一个遍历输入、发送结果并关闭自己输出的阶段，让关闭
  级联传播。

## 来源参考

- [Go 博客：流水线与取消](https://go.dev/blog/pipelines) — 经典论述，包括提前
  退出的泄漏
- [Go 博客：Go 并发模式（Rob Pike）](https://go.dev/talks/2012/concurrency.slide)
- [pkg.go.dev：errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup) — 池 +
  上下文 + 第一个错误
- [Go by Example：Worker 池](https://gobyexample.com/worker-pools)
- [pkg.go.dev：runtime.GOMAXPROCS](https://pkg.go.dev/runtime#GOMAXPROCS)

**下一章：[goroutine_safety](../goroutine_safety/) →** — 这些所有权规则能让这些
模式在竞态检测器下既不泄漏也不 panic。
