## context1 — 用 context 实现取消

```go
func countUntilCancelled(ctx context.Context) int {
    for {
        select {
        case <-ctx.Done():
            return count // 调用方已取消
        case <-time.After(time.Millisecond):
            count++
        }
    }
}
ctx, cancel := context.WithCancel(context.Background())
```

**为什么可行**

- `WithCancel` 返回一个 context 和一个 `cancel` 函数。调用 `cancel()` 会关闭
  `ctx.Done()`，于是 `select` 走那个 case，循环返回。

**底层原理**

- `Done()` 交回一个**被关闭**而不是被发送的通道——这就是为什么每个监视者同时
  被释放，以及为什么之后的接收会立即返回。在内部，`cancelCtx` 还持有它的子
  context；`cancel()` 关闭自己的通道，记录 `Err()`，然后遍历子 context 逐个
  取消。取消只沿树向下流动：取消子 context 永远不会影响它的父 context。

**常见错误**

- 以为取消会停止 goroutine。它是**协作式**的——运行时不会中断任何东西。一个
  从不 `select` `ctx.Done()`（或从不在一段段 CPU 工作之间检查 `ctx.Err()`）
  的循环，无论调用多少次 `cancel` 都会运行到结束。

**关键细节：** 在每个调用点都写 `defer cancel()`，即使你预计工作会先完成。它会
立即把子 context 从父 context 的子集合中释放；`go vet` 的 `lostcancel` 检查之
所以存在，是因为忘记它会成为一个无声的泄漏。一旦被取消，context 就保持已取消
状态——没有重置。

**另见：** select1（所基于的 `select`）· context2（由截止时间发起取消）·
concpat3（取消所防止的泄漏）· [context 章节](../README.md)

**参考资料**

- Go 博客 — Context: https://go.dev/blog/context
- src/context/context.go — `cancelCtx`, `propagateCancel`:
  https://github.com/golang/go/blob/master/src/context/context.go
- pkg.go.dev — context: https://pkg.go.dev/context
