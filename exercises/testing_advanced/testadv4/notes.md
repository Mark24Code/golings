## testadv4 — 基准测试与 b.Loop

```go
func sumSlice(nums []int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}
```

**为什么可行**

- 基准测试测量函数所做的一切；本练习是将其实现出来，使正确性测试通过。
  普通的 `go test` 运行 `Test` 而不运行 `Benchmark` —— 基准测试需要
  `go test -bench=.`。

**底层原理**

- `for b.Loop()`（Go 1.24）取代了 `for i := 0; i < b.N; i++`，并修复了两个
  长期存在的问题：循环前的准备工作**自动从计时中排除**，因此无需
  `b.ResetTimer()`；编译器也无法优化掉该调用，因此不再需要旧的“赋值给包级
  接收变量”的技巧。

**常见错误**

- 把单次基准测试运行当作测量结果。数字会随 CPU 频率、其他负载和对齐方式变动
  —— 用 `benchstat` 比较多次运行，并用 `-benchmem` 查看 B/op 和 allocs/op，
  它们通常比 ns/op 更稳定、更具可操作性。

**关键细节：**先做基准测试，再用 `pprof1` 做剖析找出**原因**，然后只改一处
并重新测量。没有这个循环的优化，其效果方向是未知的。

**另见：**testadv1 · pprof1（CPU 剖析）· pprof2（内存分配）·
slices1（带容量的 `make`）· [本章](../README.md)

**参考资料**

- pkg.go.dev — testing.B.Loop：https://pkg.go.dev/testing#B.Loop
- benchstat：https://pkg.go.dev/golang.org/x/perf/cmd/benchstat
