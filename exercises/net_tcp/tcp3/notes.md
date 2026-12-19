## tcp3 — accept 循环及其结束方式

```go
for {
    conn, err := ln.Accept()
    if err != nil {
        if errors.Is(err, net.ErrClosed) {
            return nil // ln 已关闭：这是一次关停
        }
        return err
    }
    handle(conn)
}
```

**为什么可行**

- 服务器就是围绕 `Accept` 的一个循环。关闭监听器是你停止它的方式：被阻塞的
  `Accept` 会立即返回 `net.ErrClosed`，这是一个披着错误外衣的关停信号。任何其他
  错误都是真正的错误。

**底层原理**

- `http.Server.Serve` 就是这样一个循环加上两样额外内容：它会以退避方式重试临时错误，
  并把每个连接交给一个 goroutine。其中其余的一切都属于 HTTP。

**常见错误**

- 无条件返回错误，导致每一次干净的关停都报告为失败——或者更糟，对所有错误都
  `continue`，这会把已关闭的监听器变成一个烧满一个 CPU 核心的空转循环。

**关键细节：** 应该使用 `errors.Is(err, net.ErrClosed)` 这个检查。
`err.Error() == "use of closed network connection"` 是在与一个标准库可以随时改写
的字符串比较，而它确实被改写过。

**另见：** tcp4（每个连接一个 goroutine）· errors3（`errors.Is`）·
[本章](../README.md)

**参考资料**

- pkg.go.dev — net.ErrClosed: https://pkg.go.dev/net#pkg-variables
- Go 源码 — http.Server.Serve: https://cs.opensource.google/go/go/+/master:src/net/http/server.go
