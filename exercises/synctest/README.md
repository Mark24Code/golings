# 确定性时间（testing/synctest）

并发代码一直可测，直到时间掺和进来。然后测试里长出
`time.Sleep(50 * time.Millisecond)`——长到 goroutine“应该”完成了，短到测试套件
还能跑完。这句话的两半都是猜测。在负载高的 CI 机器上，休眠太短，测试就偶发失败；
在你的笔记本上，测试套件一生都在睡眠中度过。用这种方式测试一小时的指数退避重试
根本不可能。

`testing/synctest`（Go 1.24 中为实验性，**Go 1.25** 中正式发布）消除了这种猜测。
它在一个带有**假时钟**的*气泡*（bubble）里运行测试：当气泡里的每个 goroutine
都阻塞时，就没有什么可等的了，于是时钟直接跳到下一个定时器。一小时的休眠会立即
返回，而且这种“立即”是精确的，而不是大概的。

## 1. 气泡

```go
func TestThing(t *testing.T) {
    synctest.Test(t, func(t *testing.T) {
        // 这里的一切，以及从这里启动的每个 goroutine，
        // 都在气泡内部
    })
}
```

`synctest.Test` 启动气泡，把函数作为其根 goroutine 运行，并在该函数以及它启动的
每个 goroutine 都完成时返回。在气泡内部，`time.Now`、`time.Sleep`、`time.After`、
`time.NewTimer`、`time.Tick` 和 `context` 截止时间都读取气泡的假时钟，而不是墙上
时钟。时钟从一个固定时刻开始，所以时间戳也是可复现的。

气泡是一个边界，而不是模式开关：在内部启动的 goroutine 在气泡里，外面的世界不在。
与气泡外部的 goroutine 共享通道是个错误——运行时无法判断那个 goroutine 最终是否
会发送，于是气泡的核心问题变得无法回答，它会 panic 而不是猜测。

## 2. 持久阻塞——唯一的概念

时间只在气泡里的**每个** goroutine 都*持久阻塞*时才会推进：阻塞在只有另一个
气泡内的 goroutine 才能解除的事情上。

持久阻塞：

- 通道发送/接收，且另一端在气泡内
- `select`，其中每个 case 都是这类操作
- `sync.WaitGroup.Wait`、`sync.Mutex.Lock`、`sync.Cond.Wait`
- `time.Sleep`

不是持久阻塞：

- 阻塞在 I/O 上——网络读取、文件、系统调用
- 等待与气泡外 goroutine 共享的通道
- 在 CPU 上空转，或 `runtime.Gosched()`

这个区分正是假时钟所需要的。如果前进的唯一方式是另一个气泡内的 goroutine，而它们
全都停了，那么在当前时间什么也不会发生——所以时钟可以安全地跳到下一个定时器。
如果外面的某个东西仍可能送来一个字节，那就不行。

`synctest2` 就是把这条规则写成一个失败的测试。一个 goroutine 休眠一小时并关闭
一个通道；然后测试*不等待它*就测量经过的时间。测试 goroutine 正在运行，所以气泡
没有完全阻塞，所以时钟从不移动，`time.Since(start)` 是 0。加上 `<-done` 后两个
goroutine 都持久阻塞，时钟跳跃一小时，休眠者醒来，经过的时间**恰好**是
`time.Hour`——不是“大约一小时”，是恰好。

## 3. `synctest.Wait`

```go
for range 3 {
    go func() { count.Add(1) }()
}
synctest.Wait()          // 当其他气泡内 goroutine 阻塞或完成时返回
```

`Wait` 阻塞调用 goroutine，直到气泡里*其他*每个 goroutine 都持久阻塞或已完成。
它是“睡一会儿，希望工人们已经到位”的确定性替代——它之后的断言在调度中的已知点
运行，每次运行、每台机器都是如此。

它只在气泡内部有效；从普通测试中调用它会 panic，这正是 `synctest1` 一开始在做
的事。

## 4. 它的用途

这个模式可以推广到所有曾经不可测或很慢的时间相关的东西：缓存过期、带指数退避的
重试、限流器、心跳、`context.WithTimeout` 路径、优雅关闭的宽限期。

```go
synctest.Test(t, func(t *testing.T) {
    c := NewCache(time.Hour)
    c.Set("k", "v")
    time.Sleep(2 * time.Hour)   // 瞬间
    if _, ok := c.Get("k"); ok {
        t.Error("entry should have expired")
    }
})
```

结果在微秒级运行且不会偶发失败，因为定时器和断言之间没有竞态——调度是确定性的。
把它与 `-race` 结合使用，后者在气泡内仍然正常工作。

## 常见陷阱

- **气泡在它无法解释的 I/O 上会 panic**，包括对真实服务器的 `net/http` 调用。
  在气泡内使用 `httptest` 或假的实现。
- **气泡外的 `synctest.Wait` 会 panic。** 与气泡外的 goroutine 共享通道也一样。
- **假时钟不会让 CPU 工作变成瞬间完成。** 忙循环不是阻塞的，所以它空转时时钟
  静止不动。
- **气泡的时钟是按气泡独立的**；两个气泡不共享时间，也都不反映墙上时钟。
- **API 在 1.24 和 1.25 之间发生了变化。** 实验版本是 `GOEXPERIMENT=synctest`
  背后的 `synctest.Run(func())`；正式发布版本是 `synctest.Test(t, func(*testing.T))`。
  本仓库使用 Go 1.26——用 `Test`。

## 练习列表

- **synctest1** — 把测试主体包进 `synctest.Test`，让 `synctest.Wait()` 有气泡
  可用，并在不睡眠的情况下对三个 goroutine 做断言。
- **synctest2** — 让测试 goroutine 阻塞以使假时钟前进，看着一小时的休眠立即
  解析为恰好一小时。

## 来源参考

- [pkg.go.dev：testing/synctest](https://pkg.go.dev/testing/synctest)——
  “持久阻塞”的精确定义
- [Go 博客：用 synctest 测试并发代码](https://go.dev/blog/synctest)
- [Go 1.25 发行说明](https://go.dev/doc/go1.25#testing-synctest)——正式发布，
  以及 `Run` → `Test` 的变更
- [Go issue #67434](https://github.com/golang/go/issues/67434)——提案及其设计
  讨论

**并发系列结束。** 课程中的下一部分：
[stdlib_essentials](../stdlib_essentials/)——而
[capstone](../capstone/) 会用这里的每一章构建一个并发日志摄取服务。
