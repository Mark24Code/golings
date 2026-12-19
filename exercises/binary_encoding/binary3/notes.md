## binary3 — 长度前缀帧

```go
var lenBuf [4]byte
if _, err := io.ReadFull(r, lenBuf[:]); err != nil {
    return nil, err            // 这里的 io.EOF = 发送方已经发完
}
n := binary.BigEndian.Uint32(lenBuf[:])
if n > MaxFrame {
    return nil, fmt.Errorf("%w: %d bytes", ErrFrameTooLarge, n)
}
payload := make([]byte, n)
if _, err := io.ReadFull(r, payload); err != nil {
    return nil, err            // io.ErrUnexpectedEOF = 被截断
}
```

**为什么可行**

- 与 tcp2 相同的问题——一条消息在哪里结束——但用的是另一种答案。分隔符适合文本；
  长度前缀适合二进制，因为在负载中任何字节值都可能出现，没有哪种分隔符是安全的。
  reader 在读取内容之前就先知道了大小，所以它精确地读取那么多字节然后停下。

**底层原理**

- 这是 Kafka、BitTorrent 对等协议、gRPC 的 HTTP/2 数据帧以及 TLS 记录所使用的帧
  形态。前缀的宽度是一个设计决策：四字节把消息上限设为 4 GiB，两字节为 64 KiB，
  而变长整数（varint）用一字节的开销换来了完全无上限。

**常见错误**

- 在检查 `n` 之前执行 `make([]byte, n)`。长度来自网络，所以它受攻击者控制：四个
  字节的 `0xff` 就会要求一个四 GB 的分配，而几个这样的请求就构成一次完全不需要
  带宽的拒绝服务攻击。始终先做边界检查。

**关键细节：** 两种 EOF 含义不同，而且调用方依赖这一点。
在前缀之前遇到 `io.EOF` 是流的干净结束；在此之后的任何位置遇到
`io.ErrUnexpectedEOF` 都意味着对端在帧中途死掉了。

**另见：** tcp2（分隔符分帧）· binary1（`io.ReadFull`）· errors2（`%w`）·
[本章](../README.md)

**参考资料**

- pkg.go.dev — io.ReadFull: https://pkg.go.dev/io#ReadFull
- Kafka 协议 — 按大小分隔的请求格式: https://kafka.apache.org/protocol.html
