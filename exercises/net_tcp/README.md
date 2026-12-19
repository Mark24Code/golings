# 网络（TCP）

`net/http` 隐藏了一个套接字。本章将它打开。Go 中的 TCP 服务器只有四个调用——
`Listen`、`Accept`、`Read`、`Write`——其余的一切都是关于*分帧*（一条消息在哪里结束？）
和*并发*（谁在等谁？）的决策。

这两个决策就是玩具与服务器之间的全部差别，而且无论上层协议是 Redis、HTTP、Kafka，
还是你今天下午发明的某种协议，它们都是一样的。

## 1. 监听与接受

```go
ln, err := net.Listen("tcp", "127.0.0.1:0")   // :0 = 任意空闲端口
defer ln.Close()

conn, err := ln.Accept()                      // 阻塞，直到有人连接
defer conn.Close()
```

`tcp1`。`net.Conn` 是一个附带两个地址的 `io.ReadWriteCloser`，所以你已经掌握的
每一种读写惯用法都可以原封不动地用在这里。

测试依赖的两个细节：

- **端口 0** 让内核分配一个空闲端口，`ln.Addr()` 会报告分到的是哪一个。
  在测试里硬编码 8080，正是测试套件在某个已有其他程序监听的机器上失败的根源。
- **关闭你这一侧是一条协议消息。** 对端将其视为 EOF。
  一个不关闭连接就返回的处理函数，会让客户端一直阻塞到它的截止时间。

```
   客户端                     服务器
     │   连接 ───────────►  Accept() 返回
     │   "PING\n" ──────────►  Read
     │   ◄────────── "PONG\n"  Write
     │   ◄────────── (EOF)     Close
```

## 2. 分帧：TCP 是字节流，不是消息

```go
r := bufio.NewReader(conn)
for {
    line, err := r.ReadString('\n')
    if err != nil {
        return nil            // io.EOF：对端正常关闭了连接
    }
    …
}
```

`tcp2`。这是本章最重要的一个思想。TCP 保证**顺序**和**送达**，但对*边界*不作任何
保证：一次写入了三个命令的 `Write`，可能在一个 `Read` 中到达，也可能分七次到达。
协议必须说明一条消息在哪里结束，而实践中只有两种答案——

| 分帧方式 | 形式 | 使用者 |
|---|---|---|
| **分隔符** | `…\r\n` | HTTP 头部、Redis RESP、SMTP |
| **长度前缀** | `[4 字节长度][负载]` | Kafka、BitTorrent、gRPC/HTTP2 |

`bufio.Reader` 正是让分隔符分帧正确工作的关键：它会把分隔符之后的字节保留给下一次
调用，因此被拆开的消息会被重新拼起来，而不是丢失。长度前缀分帧是
`binary_encoding` 的 `binary3`。

## 3. accept 循环及其结束方式

```go
for {
    conn, err := ln.Accept()
    if err != nil {
        if errors.Is(err, net.ErrClosed) {
            return nil        // ln 已关闭：这是一次关停
        }
        return err
    }
    handle(conn)
}
```

`tcp3`。关闭监听器是服务器停止的方式，而随后 `Accept` 返回的错误是一个披着错误
外衣的关停信号。用 `errors.Is(err, net.ErrClosed)` 来匹配它——绝不要比较错误消息
字符串，因为它已经被改写过措辞。

## 4. 每个连接一个 goroutine

```go
for {
    conn, err := ln.Accept()
    …
    wg.Add(1)
    go func() {
        defer wg.Done()
        defer conn.Close()
        handle(conn)
    }()
}
```

`tcp4`。accept 循环保持单线程；工作被移出了这个循环。于是一个慢客户端只消耗一个
goroutine——几千字节——而不是整个服务器。这正是 `http.Server` 的形态，也是阻塞式
代码在 Go 中能够扩展的原因。

随之而来的是两项义务：

- **共享状态需要加锁。** 这里每个处理函数都会触碰同一个计数器，未加保护的 `n++`
  就是数据竞争。golings 在每个练习上都运行 `go test -race`，所以它会大声报错，
  而不是产出看似合理的数字。
- **需要一个 `WaitGroup`，这样关停才意味着关停。** 没有它，`Serve` 会在处理函数
  仍在写入时返回。

在生产环境中你还应该*限制* goroutine 的数量——用信号量通道或工作池——因为
"每个连接一个 goroutine"也意味着"每个攻击者一个 goroutine"。

## 常见陷阱

- **永远不要假设一次 `Read` 就是一条消息。** 显式分帧。
- **来自连接的 `io.EOF` 不是失败**——那是对端在说它已经发完了。
- **要关闭连接**，否则对端会一直等到它的截止时间。
- **关停时用 `errors.Is(err, net.ErrClosed)`**，不要做字符串匹配。
- **用截止时间，而不是超时。** `conn.SetDeadline(time.Now().Add(d))` 是绝对的，
  会作用于已经在途的读写，并且必须在每次操作前重新设置。没有它，一个停止发送的
  对端会把一个 goroutine 永远钉住。
- **`bufio.Scanner` 的令牌上限是 64 KiB**，超过之后会静默停止。
- **监听 `127.0.0.1`，而不是 `:`**，除非你确实希望被外部访问。

## 练习列表

- **tcp1** — 接受一个连接，回复一行，然后关闭它。
- **tcp2** — 保持连接打开，从字节流中分帧出多条命令。
- **tcp3** — 一个在监听器关闭时能干净停止的 accept 循环。
- **tcp4** — 每个连接一个 goroutine，并为它们共享的状态加锁。

## 接下来去哪

本章是三个 byox 课程的地基。Redis（115 个阶段）以 Listen/Accept 和 RESP 开头，
RESP 是一种分隔符分帧的协议；HTTP 服务器课程（14 个阶段）就是这个循环加上请求解析；
Kafka（25 个阶段）则把分隔符换成了长度前缀。这三门课从第 1 阶段起就假设：字节流
不是消息队列。

## 参考资料

- [pkg.go.dev: net](https://pkg.go.dev/net) ·
  [net.Conn](https://pkg.go.dev/net#Conn) ·
  [bufio.Reader](https://pkg.go.dev/bufio#Reader)
- [RFC 9293 — TCP](https://www.rfc-editor.org/rfc/rfc9293) — §3.1 关于流抽象
- [Redis 协议（RESP）](https://redis.io/docs/latest/develop/reference/protocol-spec/)
  — 一个值得从头到尾读一遍的分隔符分帧协议；它很短

**下一章：[binary_encoding](../binary_encoding/) →** — 当负载不是文本时，往这些帧
*里面*放什么。
