## process4 — 捕获信号，而不是因它而死

```go
ctx, stop := signal.NotifyContext(parent, syscall.SIGINT, syscall.SIGTERM)
defer stop()
<-ctx.Done()
```

或者手动构建——值得亲手做一次：

```go
ch := make(chan os.Signal, 1)          // 带缓冲：发送永远不会阻塞
signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
go func() {
    defer signal.Stop(ch)
    select {
    case <-ch:
    case <-parent.Done():
    }
    cancel()
}()
```

**为什么可行**

- SIGTERM 的默认处置是立即终止进程：不执行被 defer 的函数，不刷新缓冲区，不道别。
  `signal.Notify` 会针对你指定的信号替换这一行为，把一个致命事件变成通道上的一个值
  ——正是这一点让优雅关停在根本上成为可能。

**底层原理**

- 运行时的信号处理程序只做在这种上下文中安全的一件事：非阻塞发送。如果没有接收方
  准备好接收，**信号就会被丢弃**——这就是为什么通道必须带缓冲，也是为什么文档对此
  强调再三。一个槽位就够了：在还没处理第一个 SIGTERM 之前又来了第二个，并不代表
  任何新信息。

**常见错误**

- 从不调用 `signal.Stop`（或 `NotifyContext` 返回的 `stop`）。处理函数会一直安装着，
  之后的信号继续落入一个没人读取的通道，进程就变成了只有 `kill -9` 才能停止的进程。

**关键细节：** SIGKILL 和 SIGSTOP 无法被捕获、阻塞或忽略——内核强制执行这一点。
进程在退出途中想做的所有事情都必须在 SIGTERM 时完成，这正是为什么监控程序先发送
SIGTERM，只在宽限期之后才发送 SIGKILL。

**另见：** logingest5（优雅地关闭 HTTP）· context1（取消）·
process3（被信号杀死的子进程报告什么）· [本章](../README.md)

**参考资料**

- pkg.go.dev — os/signal: https://pkg.go.dev/os/signal
- pkg.go.dev — signal.NotifyContext: https://pkg.go.dev/os/signal#NotifyContext
