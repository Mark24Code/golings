## tcp4 — 每个连接一个 goroutine

```go
for {
    conn, err := ln.Accept()
    if err != nil { /* … */ }

    wg.Add(1)
    go func() {
        defer wg.Done()
        defer conn.Close()
        handle(conn, c)
    }()
}
```

**为什么可行**

- accept 循环保持单线程，而*工作*被移出了这个循环。于是一个慢客户端只占用一个
  goroutine——几千字节的栈——而不是整个服务器。这就是 Go 接管网络服务的原因：
  你本来就会写的阻塞式代码，只需加一个词就变成了并发的。

**底层原理**

- 运行时在底层通过 epoll/kqueue 把这些 goroutine 复用到少数几个 OS 线程上。
  阻塞的 `conn.Read` 会挂起它的 goroutine 并释放线程，因此一万个空闲连接只需要
  一万个很小的栈，而不是一万个线程。

**常见错误**

- 在处理函数之间共享状态却不加锁。`Counter` 会被每个连接同时触碰，未加保护的
  `c.n++` 是数据竞争：它甚至可能产生看起来合理的数字。`go test -race`——golings
  总是会运行它——会把这种情况变成你能看到的失败。

**关键细节：** 无限制的 goroutine 是一种拒绝服务途径；真正的服务器会用信号量通道
或工作池来限制它们。这里的 `WaitGroup` 做的是另一件不同但也必要的事：它阻止
`Serve` 在某个处理函数仍在写入时返回。

**另见：** concurrency_patterns2（扇入）· safety1（保护共享状态）·
sync1（`Mutex`）· [本章](../README.md)

**参考资料**

- pkg.go.dev — sync.WaitGroup: https://pkg.go.dev/sync#WaitGroup
- The Go Blog — Go 的工作窃取调度器: https://go.dev/blog/go15gc
