## logingest5 — 优雅停机，以及你绝不能从它派生的 context

```go
serveErr := make(chan error, 1)
go func() { serveErr <- srv.Serve(ln) }()

select {
case err := <-serveErr:
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
case <-ctx.Done():
	shutCtx, cancel := context.WithTimeout(context.Background(), grace)
	defer cancel()
	return srv.Shutdown(shutCtx)
}
```

**为什么可行**

- `srv.Serve` 会阻塞直到服务器停止，因此它不能同时充当监视 `ctx` 的东西。把它移到 goroutine 中，就把“阻塞调用”变成了“通道上的值”，`select` 可以同时等待它和取消信号。
- `srv.Shutdown` 先停止监听器，因此不会再接受*新*连接，然后等待已经在运行的处理器返回。这个顺序就是“优雅”的全部含义。
- `http.ErrServerClosed` 不是失败。`Serve` 总是返回非 nil 错误，而这个特定的错误意味着“有人调用了 Shutdown”——把它映射为 `nil`，才能让调用方把非 nil 返回视为真正的问题。

**关键细节：**停机用的 context 派生自 `context.Background()`，绝不能派生自 `ctx`。当这个分支运行时，`ctx` *已经被取消*——从它派生的 context 一出生就已过期，`Shutdown` 会立即看到已超过的截止时间，并关闭活动连接而不是等待它们。结果是“优雅”停机与完全不停机一样突兀，而且它能通过所有没有正在处理请求的测试。这就是为什么存在处理中请求的测试。

**关键细节：**`make(chan error, 1)`——缓冲区不是优化。如果 `ctx` 先被取消，`select` 走另一个分支，就再也没有人会从 `serveErr` 接收。在无缓冲通道上，`Serve` goroutine 会永远阻塞在发送上：每次调用泄漏一个 goroutine，并连带让整个 `http.Server` 存活下去。一个槽位的缓冲让它能够发送并退出。

**关键细节：**在测试中，每个请求都通过带有 `Timeout` 的客户端发出。监听器在 `Serve` 运行*之前*就已经打开，因此一个从不接受连接的 `Serve` 仍然会完成 TCP 握手——连接建立了，然后沉默。对这种情况直接使用 `http.Get` 会阻塞直到测试二进制自身的超时，把一个清晰的失败变成十分钟的挂起。测试中客户端上的超时不是锦上添花；它们让错误的实现能够*报告*失败而不是*卡住*。

**参考资料**

- pkg.go.dev — http.Server.Shutdown: https://pkg.go.dev/net/http#Server.Shutdown
- pkg.go.dev — http.ErrServerClosed: https://pkg.go.dev/net/http#ErrServerClosed
- Go blog — Contexts and structs: https://go.dev/blog/context-and-structs
