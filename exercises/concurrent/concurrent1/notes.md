## concurrent1 — goroutine + WaitGroup

```go
var wg sync.WaitGroup
var mu sync.Mutex
for i := 0; i < goroutines; i++ {
    wg.Add(1)
    go func(i int) {
        defer wg.Done()
        mu.Lock()
        fmt.Fprintf(buf, "Hello from goroutine %d!\n", i)
        mu.Unlock()
    }(i)
}
wg.Wait()
```

**为什么可行**

- `go func(){...}()` 启动一个 **goroutine**（一个轻量级并发任务）。
  `sync.WaitGroup` 对它们计数：每个启动前 `Add(1)`，结束时 `Done()`，
  而 `Wait()` 阻塞直到全部完成。`mu.Lock()` 串行化对共享 `buf` 的访问，
  所以写入不会产生竞态。

**底层原理**

- `WaitGroup` 是一个计数器加一个信号量。`Add`/`Done` 是对同一个字的原子加法；
  `Wait` 把调用 goroutine 停驻，把计数器变成零的 `Done` 唤醒它。没有任何自旋。
  每个 goroutine 花费一个 2 KB 的栈，通过复制来增长，所以几千个也不足为奇。

**常见错误**

- 在 goroutine *内部*调用 `wg.Add(1)`。它会与 `Wait` 产生竞态：`Wait` 运行时
  计数器可能仍然是 0，于是 `Wait` 返回，而 goroutine 仍在写入。始终把 `Add`
  放在 `go` 之前。

**关键细节：** 第一行写 `defer wg.Done()`，这样提前返回和 panic 仍会递减——
漏掉的 `Done` 会让 `Wait` 永远死锁。在 Go 1.22 之前，把 `i` 作为参数传入是
强制的，因为所有迭代共享同一个循环变量；从 1.22 起每次迭代都有自己的变量，
所以普通闭包也是正确的。输出顺序永远没有保证——对内容做断言，而不是顺序。

**另见：** concurrent2（没有锁的竞态）· sync1（结构体中的互斥锁）·
safety1（`wg.Go`，Go 1.25）· [goroutine 章节](../README.md)

**参考资料**

- Go 内存模型: https://go.dev/ref/mem
- pkg.go.dev — sync.WaitGroup: https://pkg.go.dev/sync#WaitGroup
- Go 之旅 — goroutine: https://go.dev/tour/concurrency/1
