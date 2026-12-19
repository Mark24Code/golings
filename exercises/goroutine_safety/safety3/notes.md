## safety3 — 通道所有权

```go
ch := make(chan int, len(nums))
for _, n := range nums { ch <- n }
close(ch) // 所有者（生产者）负责关闭，恰好一次

for range 3 {
    wg.Go(func() {
        for v := range ch { total.Add(int64(v)) } // 消费者只接收
    })
}
```

**为什么可行**

- 关闭是在宣布“不会再有发送了”。只有发送者才能诚实地做出这个承诺，所以生产者
  关闭一次，三个工人只是遍历直到通道被读空并关闭。

**底层原理**

- `close` 翻转通道上的一个标志，并唤醒所有停驻在它的等待队列中的 goroutine。
  关闭一个已经关闭的通道会以 `close of closed channel` 引发 panic，而关闭之后
  再发送会以 `send on closed channel` 引发 panic——两者在实践中都不可恢复，
  因为它们会在竞争落败的那个工人里触发，而不是在犯错的代码处。

**常见错误**

- 让消费者“在完成时”关闭。有三个工人时，第一次关闭成功，第二次会杀死程序。
  它还依赖于负载：只有一个工人时这个 bug 永远不会暴露。

**关键细节：** 把规则做成结构性的而不是靠记忆——交给消费者一个只接收的
`<-chan T`，`close` 就无法编译通过。当多个生产者共享一个输出时，没有谁单独
拥有它，所以把所有权提升到一个关闭者 goroutine：
`go func(){ wg.Wait(); close(out) }()`（concpat2）。要从消费者一侧停止生产者，
就取消 context——永远不要关闭数据通道。

**另见：** channels2（方向类型）· concpat2（关闭者 goroutine）·
concurrent3（发送者关闭）· [safety 章节](../README.md)

**参考资料**

- Go 规范 — Close: https://go.dev/ref/spec#Close
- Go 博客 — 流水线与取消: https://go.dev/blog/pipelines
- pkg.go.dev — sync.WaitGroup.Go: https://pkg.go.dev/sync#WaitGroup.Go
