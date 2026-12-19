## synctest1 — 在气泡中运行测试

```go
synctest.Test(t, func(t *testing.T) {
    var count atomic.Int64
    for range 3 {
        go func() { count.Add(1) }()
    }
    synctest.Wait() // 阻塞直到气泡里的每个 goroutine 都空闲
    // 现在 count 可靠地为 3
})
```

**为什么可行**

- `testing/synctest`（Go 1.25 正式发布）在**气泡**中运行函数体。`synctest.Wait()`
  在气泡里*其他*每个 goroutine 都持久阻塞或完成时返回，所以断言在调度中的已知点
  运行，而不是希望中的点。

**底层原理**

- 气泡跟踪在其中启动的 goroutine，并知道每个 goroutine 是否阻塞在只有另一个
  气泡内 goroutine 才能满足的事情上——*持久阻塞*。通道操作、`WaitGroup.Wait`、
  互斥锁和 `time.Sleep` 符合；I/O 以及与外部世界共享的通道不符合，因为运行时
  无法知道它们何时完成。

**常见错误**

- 在气泡外调用 `synctest.Wait()`——它会 panic，这正是这个练习一开始的情况。
  气泡是一个边界：所有参与的东西都必须在 `synctest.Test` 内部启动。

**关键细节：** 这替代了 `time.Sleep(50*time.Millisecond)` 然后祈祷。那次睡眠
是一个猜测，在负载高的 CI 上同时太短（偶发失败），在其他任何地方又太长（测试套件
变慢）。`Wait` 是确定性的且瞬间完成，而 `-race` 在气泡内仍然正常工作。

**另见：** synctest2（假时钟）· concurrent1（作为非测试替代方案的
`WaitGroup`）· testadv1（子测试）· [synctest 章节](../README.md)

**参考资料**

- pkg.go.dev — testing/synctest: https://pkg.go.dev/testing/synctest
- Go 博客 — 用 synctest 测试并发代码: https://go.dev/blog/synctest
- Go 1.25 发行说明: https://go.dev/doc/go1.25#testing-synctest
