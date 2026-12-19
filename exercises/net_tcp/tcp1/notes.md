## tcp1 — 接受一个连接并回复它

```go
conn, err := ln.Accept()
if err != nil {
    return err
}
defer conn.Close()

line, err := bufio.NewReader(conn).ReadString('\n')
if err != nil {
    return err
}
if line == "PING\n" {
    _, err = conn.Write([]byte("PONG\n"))
}
return err
```

**为什么可行**

- `net.Listener` 是一个待处理连接的队列。`Accept` 会阻塞直到有一个连接到来，然后
  交回一个 `net.Conn`，它带有一个地址，是一个 `io.ReadWriteCloser`——所以你所知道
  的关于 reader 和 writer 的一切都可以原封不动地应用。

**底层原理**

- 监听器由 `net.Listen("tcp", "127.0.0.1:0")` 创建。端口 **0** 表示"任意空闲端口"，
  `ln.Addr()` 会报告内核选中的是哪一个。这样测试就能获得一个服务器，而不必硬编码
  一个可能已被占用的端口。

**常见错误**

- 不关闭连接。客户端接下来的读取会阻塞到它的截止时间，而不是看到 EOF，因为在 TCP
  上说"我已经发完了"的*唯一*方式就是关闭你这一侧。这里的 `defer conn.Close()`
  不是为了整洁，而是协议的一部分。

**关键细节：** `Write` 返回它写入了多少字节。对于简短的回复，它总是写入全部字节；
对于较大的回复则未必，这正是 `io.Copy` 和 `Fprintf` 存在的理由，而手写的写入循环
通常不应该存在。

**另见：** tcp2（一个连接上的多条消息）· files1 ·
[本章](../README.md)

**参考资料**

- pkg.go.dev — net.Listener: https://pkg.go.dev/net#Listener
- pkg.go.dev — net.Conn: https://pkg.go.dev/net#Conn
