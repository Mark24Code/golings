## pprof1 — StopCPUProfile 就是刷新

```go
if err := pprof.StartCPUProfile(w); err != nil {
    return err
}
defer pprof.StopCPUProfile()
work()
```

**为什么可行**

- `StartCPUProfile` 开始采样，但样本会被缓冲 —— 它们**只有在
  `StopCPUProfile` 运行时才会写入 `w`**。没有它，写入器会保持空，
  而且没有任何错误报告。

**底层原理**

- 分析器每秒中断进程约 100 次，并记录每个 goroutine 的栈。采样意味着
  开销低（几个百分点），但也具有统计性：罕见但慢的路径可能不可见，
  而非常短的负载产生的样本太少，说明不了什么。

**常见错误**

- 在函数体末尾调用 `Stop` 而不是 defer 它。任何提前返回都会让性能分析
  保持**开启**，下一次 `StartCPUProfile` 就会因 "cpu profiling already in use"
  而失败。

**关键细节：** 实际上你很少手写这些 —— `go test -cpuprofile
cpu.out -bench .` 会替你完成，然后 `go tool pprof cpu.out` 打开查看器。
读 `top` 时要区分 flat（本函数内的时间）和 cum（包含被调用者）：cum 高、
flat 低，说明开销在下游。

**另见：** pprof2（内存）· pprof3（运行中的服务器）· testadv4（基准测试）·
defer2 · [本章](../README.md)

**参考资料**

- pkg.go.dev — runtime/pprof: https://pkg.go.dev/runtime/pprof
- Go 博客 — Profiling Go Programs: https://go.dev/blog/pprof
