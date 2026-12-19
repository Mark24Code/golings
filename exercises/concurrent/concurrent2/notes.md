## concurrent2 — 用互斥锁保护的计数器

```go
var counter int
var mu sync.Mutex
go func() {
    defer wg.Done()
    mu.Lock()
    counter++
    mu.Unlock()
}()
```

**为什么可行**

- 100 个 goroutine 各自执行 `counter++`。因为 `++` 是读-改-写（不是原子操作），
  `sync.Mutex` 把它们串行化，所以没有递增丢失——总数恰好是 100。

**底层原理**

- `counter++` 编译为加载、相加、存储。两个加载相同值的 goroutine 会存储相同
  结果，一次递增就消失了——没有崩溃，只是一个悄悄偏小的数字。`Lock` 在无竞争
  时是一次比较并交换；只有竞争者才会停驻在互斥锁的信号量上。

**常见错误**

- 以为测试通过就证明代码正确。没有锁时，这个测试在快机器上*有时*会打印 100。
  无论哪种情况竞态都是真的——`go test -race` 会确定性地报告它，这就是为什么
  `mise run test` 总是传递 `-race`。

**关键细节：** 互斥锁是通用的答案，因为它能同时覆盖多个字段。对于这一个字，
`atomic.Int64.Add(1)`（sync3）无需加锁就能完成同样的工作。一旦两个字段必须
彼此保持一致，原子操作就帮不上忙，你需要互斥锁。

**另见：** sync1（作为结构体字段的同一把锁）· sync3（原子替代方案）·
concurrent3（完全避免共享）· [goroutine 章节](../README.md)

**参考资料**

- 竞态检测器: https://go.dev/doc/articles/race_detector
- Go 内存模型: https://go.dev/ref/mem
- Go by Example — 互斥锁: https://gobyexample.com/mutexes
