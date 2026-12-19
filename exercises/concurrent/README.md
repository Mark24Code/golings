# 并发（goroutine）

goroutine 是一个在你的程序其余部分继续运行时同时运行的函数。只要在调用前加上
`go` 就启动了一个，这就是全部语法——没有要配置的线程对象，没有要设定大小的
线程池，也没有要持有的 future。你放弃的是控制权：调用方不知道 goroutine 何时
运行、是否已经结束，也不知道它在读取一个你正在写的变量时看到了什么。

本系列其余的一切都是为了把这控制权买回来。`sync.WaitGroup` 回答*它们完成了吗*，
通道回答*我如何把一个值交出去*，互斥锁回答*谁可以访问这块内存*，而 `context`
回答*我如何告诉它们停下*。这三个练习覆盖了前两者，并故意走进那个催生其余一切的
数据竞态。

## 1. `go f()` 实际要花多少代价

goroutine 不是操作系统线程。运行时分配一个小 `g` 结构体和一个 **2 KB 的栈**，
然后把它交给调度器；一个操作系统线程从 1–8 MB 的栈加上内核簿记开始。这就是
为什么一个 Go 程序可以容纳几十万个 goroutine，而每请求一线程的程序不能。

栈之所以小，是因为它按需增长：当一次函数调用会使其溢出时，运行时会分配一个
更大的栈，把旧的复制过去，并重写其中的指针。因此 goroutine 的栈不是稳定的地址
——这也是根本不要对它们做地址推理的好理由。

调度采用 GMP 模型：**G**（goroutine）排在 **P**（处理器，数量为 `GOMAXPROCS`，
默认每个 CPU 一个）的队列上，由 **M**（操作系统线程）来执行。阻塞在通道或
互斥锁上的 goroutine 会停驻，它的 M 会去接另一个 G；阻塞在系统调用中的
goroutine 会把它的 P 交给另一个 M。这一切对你都不可见，这正是重点。

```mermaid
flowchart TB
  subgraph P0["P0 · 运行队列"]
    Q0["G G G"]
  end
  subgraph P1["P1 · 运行队列"]
    Q1["G G"]
  end
  subgraph P2["P2 · 运行队列"]
    Q2["G"]
  end
  P0 --- M0["M0 · OS 线程"]
  P1 --- M1["M1 · OS 线程"]
  P2 --- M2["M2 · OS 线程"]
  M0 --> CPU["CPU 核心"]
  M1 --> CPU
  M2 --> CPU
```

```ascii
GOMAXPROCS=4

  P0 [G G G]  P1 [G G]  P2 [G]  P3 [G G G]   运行队列
   |           |         |       |
  M0          M1        M2      M3           OS 线程
   +-----------+---------+-------+
              4 个 CPU 核心
```

## 2. `go` 启动它，但没有东西等待它

`go f()` 立即返回。如果 `main` 在 goroutine 仍在运行时返回，进程会退出并把它们
一起带走——没有 panic，没有消息，只是输出缺失。如果你删掉 `WaitGroup`，
`concurrent1` 正是以这种方式失败。

没有 goroutine 句柄，没有 join，没有 id。如果你想知道工作已经完成，你必须自己
安排信号：一个 `WaitGroup`、一个通道，或者一个 `done` 闭包。这是“测试在我本地
通过但在 CI 里失败”最常见的根源——测试读取的值，goroutine 还没写进去。

## 3. WaitGroup：统计未完成的数量

`sync.WaitGroup` 是一个计数器加一个停车场：

```go
var wg sync.WaitGroup
for i := 0; i < 3; i++ {
    wg.Add(1)              // 计数器 ++（在 go 语句之前）
    go func() {
        defer wg.Done()    // 计数器 --（总会执行，即使发生 panic）
        work(i)
    }()
}
wg.Wait()                  // 停驻直到计数器 == 0
```

`Add` 和 `Done` 是对同一个字的原子加法；`Wait` 把调用 goroutine 停驻在一个
信号量上，把计数器降到零的那个 `Done` 会唤醒所有等待者。没有任何自旋。

由于计数器就是一个普通数字，引出两条规则：

- **`Add` 放在 `go` 之前，绝不要在它里面。** `go func() { wg.Add(1); … }()`
  会与 `Wait` 产生竞态——`Wait` 运行时计数器可能仍然是 0，于是 `Wait` 返回，
  而 goroutine 继续写入没人保护的内存。
- **把 `defer wg.Done()` 放在 goroutine 的第一行。** 这样提前 `return`、
  `t.Fatal` 或 panic 仍会递减它。漏掉的 `Done` 意味着 `Wait` 永远阻塞：
  `all goroutines are asleep - deadlock!`

从 Go 1.25 起，整个模式有了简写——`wg.Go(func(){ … })` 一次调用就完成
`Add(1)`、`go` 和 `defer Done()`。`goroutine_safety` 的练习使用它；这三个
练习把它写开，这样你能看到计数器。

## 4. 练习带你走进的竞态

`concurrent2` 启动 100 个 goroutine，每个执行 `counter++`，并期望结果为 100。
它得不到 100，因为 `++` 是三个机器步骤——加载、相加、存储——而两个加载了相同
值的 goroutine 会存储相同的结果。一次递增消失了。什么也没崩溃；数字悄悄出错
了，这更糟。

让这一点显现出来的工具是竞态检测器：

```sh
go test -race ./...      # `mise run test` 已经这样做了
```

它会给每次内存访问插桩，并报告两个 goroutine、地址以及双方的栈。**一个从未在
`-race` 下运行过的并发测试，就是没被测试过。** 写下第一句 `go` 时就要认真对
待这个标志——`sync` 章节讲的是让报告消失的工具，但这个标志告诉你是否需要工具。

`concurrent3` 展示了另一种答案，也是 Go 围绕其设计的答案：不是两个 goroutine
共享一个变量，而是一个发送值、另一个接收值。这次交接*就是*同步，没有共享状态
需要保护。

## 常见陷阱

- **活得超出其用途的 goroutine 就是泄漏。** 它会持有自己的栈和它引用的所有
  东西，直到返回。永远阻塞在没人发送的通道上，它在堆增长之前都不可见。
- **循环变量在 Go 1.22 之前是个陷阱。** 在那之前，每次迭代共享同一个 `i`，
  所有 goroutine 通常都看到最后一个值，所以修复方法是
  `go func(i int){…}(i)`。从 1.22 起每次迭代都有新变量，普通的闭包就是正确的。
  本仓库使用 Go 1.26；传参形式仍然可用且无害，但不再是必需的。
- **绝不要复制 `WaitGroup`。** 传 `*sync.WaitGroup`。副本有它自己的计数器，
  对它调用 `Done` 不会递减 `Wait` 正在监视的任何东西。`go vet` 能抓住大多数
  这类问题。
- **重用 `WaitGroup`** 只有在 `Wait` 返回之后才合法；与 `Wait` 并发地调用
  `Add` 不合法。
- **输出顺序不是 bug。** goroutine 调度是不确定的，所以 `concurrent1` 可能打印
  2、0、1。只对集合做断言，绝不对顺序做断言。

## 练习列表

- **concurrent1** — 启动三个 goroutine，用互斥锁保护共享的 `bytes.Buffer`，
  并用 `WaitGroup` 等待三者全部完成。
- **concurrent2** — 100 个 goroutine 递增一个计数器。让总数正确；先用 `-race`
  运行，看看这个失败被点名。
- **concurrent3** — 通过通道在 goroutine 之间传递值而不是共享它们：发送、
  `close`，然后用 range 接收直到关闭。

## 来源参考

- [Go 内存模型](https://go.dev/ref/mem)——"happens before" 的含义，以及 `go`、
  通道和 `sync` 实际提供的保证
- [Effective Go：并发](https://go.dev/doc/effective_go#concurrency)
- [Go 规范：Go 语句](https://go.dev/ref/spec#Go_statements)
- [pkg.go.dev：sync.WaitGroup](https://pkg.go.dev/sync#WaitGroup) ·
  [`WaitGroup.Go`](https://pkg.go.dev/sync#WaitGroup.Go)（Go 1.25）
- [竞态检测器](https://go.dev/doc/articles/race_detector)
- [Go 之旅：goroutine](https://go.dev/tour/concurrency/1)

**下一章：[channels](../channels/) →**——`concurrent3` 用到的交接方式，
并明确讲解它的缓冲与方向规则。
