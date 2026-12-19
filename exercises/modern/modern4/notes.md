## modern4 — WaitGroup.Go

```go
for _, n := range nums {
    wg.Go(func() {
        total.Add(int64(n))
    })
}
wg.Wait()
```

**为什么可行**

- `wg.Go(f)`（Go 1.25）完成 `Add(1)`、启动 goroutine 并延迟 `Done()`——一次调用
  完成三行舞步。有问题的版本使用裸 `go` 而没有 `Add`，所以计数器从不增加，
  `Wait` 立即返回，`total` 在 goroutine 运行之前就被读取了。

**底层原理**

- 它消除的两个经典失败模式正是这些：**根本没有 `Add`**（`Wait` 提前返回，如这里
  所示），以及**在 goroutine 内部 `Add`**，这会与 `Wait` 产生竞争——当 `Wait`
  检查时计数器可能仍然是 0。

**常见错误**

- 以为 `wg.Go` 也取代了等待。它没有：`wg.Wait()` 仍然是阻塞直到计数归零的那个调用。

**关键细节：** 累加器是 `atomic.Int64` 是有原因的——多个 goroutine 并发地向它
累加，普通的 `int64` 会构成数据竞争，`go test -race` 会报告它。`wg.Go` 处理的是
计数，而不是共享。

**另见：** concurrent1（长形式）· sync3（原子操作）· safety1 ·
[本章](../README.md)

**参考资料**

- pkg.go.dev — sync.WaitGroup.Go：https://pkg.go.dev/sync#WaitGroup.Go
- Go 1.25 发布说明：https://go.dev/doc/go1.25
