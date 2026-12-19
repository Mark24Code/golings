## concpat3 — 流水线

```go
func double(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        for n := range in {
            out <- n * 2
        }
        close(out) // 上游完成后关闭下游
    }()
    return out
}
// double(generate(1, 2, 3)) → 2, 4, 6
```

**为什么可行**

- 每个阶段恰好拥有一个通道——它创建的那个——并在其输入耗尽时关闭它。于是关闭会
  级联：生成器关闭，`double` 的 `range` 结束，`double` 关闭，消费者的循环结束。
  任何地方都不需要协调代码。

**底层原理**

- 通道是无缓冲的，所以每个阶段只能以下一阶段消费的速度运行：一次发送会停住，直到
  下游的接收到来。这是免费的背压——生成器无法抢先运行并在内存中构建一个无界的队列。

**常见错误**

- 提前离开流水线。`for v := range double(...) { if v > 4 { break } }` 会让该阶段的
  goroutine 停在一个永远无人接收的发送上——经典的 Go goroutine 泄漏：静默、永久、
  测试无法发现。给每个阶段传入一个 `ctx`，并在发送的同时 select `ctx.Done()`。

**关键细节：** 在 goroutine 内第一行写 `defer close(out)` 比在末尾关闭更稳妥——
它能挺过阶段遇到错误时的提前 `return`。阶段通过嵌套组合（`filter(double(generate(…)))`）
恰恰是因为每个阶段都接收并返回 `<-chan T`。

**另见：** context1（修复泄漏的取消）· concpat2（fan-in）· channels2（方向）·
safety3（所有权）· [模式章节](../README.md)

**参考资料**

- Go 博客 — 流水线与取消：https://go.dev/blog/pipelines
- Go 博客 — Go 并发模式：https://go.dev/talks/2012/concurrency.slide
- pkg.go.dev — context：https://pkg.go.dev/context
