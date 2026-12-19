## concpat1 — worker 池

```go
func square(jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
    defer wg.Done()
    for n := range jobs { // 每个 worker 拉取任务直到 jobs 关闭
        results <- n * n
    }
}
```

**为什么可行**

- 固定数量的一组 worker 都 `range` 遍历**同一个** `jobs` 通道——Go 会把每个排队
  的任务交给空闲的 worker，从而分散负载。关闭 `jobs` 会结束每个 worker 的循环；
  随后 `wg.Wait()` 知道它们都完成了，于是 `results` 可以被关闭并排空。

**底层原理**

- 这里没有调度器或工作窃取代码：停在空通道上的 worker 会留在它的接收队列里，每次
  发送恰好唤醒其中一个。这就是为什么慢任务不会让其他 worker 空等——提前完成任务的
  worker 已经回到队列里请求下一个任务了。

**常见错误**

- 在 `wg.Wait()` 之前关闭 `results`。仍在循环中的落单者随后会向已关闭的通道发送，
  程序就会 panic。顺序由所有权确定：`close(jobs)` 结束所有 worker，`wg.Wait()`
  证明不会再有 worker 发送，只有这时 `close(results)` 才安全。

**关键细节：** worker 数量是一个**上限**，而不是速度设置。对于 CPU 密集型工作，
`runtime.GOMAXPROCS(0)` 是合理的默认值；对于 I/O 密集型工作，N 是你所调用对象上的
并发上限——这就是为什么池是避免向一个只能容忍 50 个连接的服务打开上千个连接的标准
做法。

**另见：** concpat2（fan-in 的关闭 goroutine）· concpat3（提前退出时的泄漏）·
channels2（有方向的参数）· [模式章节](../README.md)

**参考资料**

- Go 博客 — 流水线与取消：https://go.dev/blog/pipelines
- pkg.go.dev — errgroup（池 + 上下文 + 第一个错误）：
  https://pkg.go.dev/golang.org/x/sync/errgroup
- Go by Example — Worker 池：https://gobyexample.com/worker-pools
