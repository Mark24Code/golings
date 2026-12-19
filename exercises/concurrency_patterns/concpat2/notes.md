## concpat2 — fan-in

```go
func merge(chans ...<-chan int) <-chan int {
    out := make(chan int)
    var wg sync.WaitGroup
    for _, c := range chans {
        wg.Add(1)
        go func(c <-chan int) {
            defer wg.Done()
            for v := range c { out <- v }
        }(c)
    }
    go func() { wg.Wait(); close(out) }()
    return out
}
```

**为什么可行**

- 每个输入通道对应一个复制者 goroutine，把值转发到共享的 `out`。每个复制者知道自己
  的输入何时结束；`WaitGroup` 告诉关闭者它们**全部**都结束了。

**底层原理**

- 关闭者必须是自己的 goroutine：`merge` 必须立即返回 `out`，好让调用者开始接收，
  而 `wg.Wait()` 在调用者排空复制者们的发送之前无法完成。在 `merge` 内部阻塞于
  `Wait` 会造成死锁——调用者在等返回，复制者们在等调用者。

**常见错误**

- 期望输出保持输入顺序。多个复制者竞争向 `out` 发送，所以交织顺序是任意的，每次
  运行都会变化。如果顺序重要，就给值加上索引标签并在收集后排序——fan-in 不是有序
  工作的正确形状。

**关键细节：** 返回类型是 `<-chan int`，只接收。创建通道的函数拥有它，返回受限类型
让调用者关闭它成为编译错误——所有权规则由类型系统而不是注释来强制执行。

**另见：** concpat1（池）· concpat3（流水线）· safety3（为什么恰好一个关闭者）·
channels2（有方向的类型）· [模式章节](../README.md)

**参考资料**

- Go 博客 — 流水线与取消：https://go.dev/blog/pipelines
- Go 规范 — 通道类型：https://go.dev/ref/spec#Channel_types
- pkg.go.dev — sync.WaitGroup：https://pkg.go.dev/sync#WaitGroup
