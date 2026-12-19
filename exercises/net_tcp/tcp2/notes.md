## tcp2 — 分帧：在字节流中找出消息

```go
r := bufio.NewReader(conn)
for {
    line, err := r.ReadString('\n')
    if err != nil {
        return nil // 客户端关闭了连接；不是失败
    }
    cmd := strings.TrimSuffix(line, "\n")
    if cmd == "QUIT" {
        return nil
    }
    fmt.Fprintf(conn, "%s\n", strings.ToUpper(cmd))
}
```

**为什么可行**

- TCP 是**字节流**，不是消息队列。客户端的一次 `Write` 可能分三次 `Read` 到达，
  三次 `Write` 也可能一次到达。分隔符——这里是换行符——是唯一能说明消息在哪里结束
  的东西，而 `bufio.Reader` 会在调用之间保留剩余内容，因此被拆开的消息会被重新拼
  起来，而不是丢失。

**底层原理**

- 发送方的 Nagle 算法和接收方的延迟 ACK 都会合并小的写入，所以"一次写、一次读"
  在回环接口上一直成立，直到它不再成立。分帧 bug 在真实网络上可以复现，而在你的
  笔记本上永远复现不了。

**常见错误**

- 把读取错误当作失败。来自连接的 `io.EOF` 意味着对端干净地关闭了连接，这是对话的
  正常结束——把它报告为错误会让每一个行为良好的客户端看起来都像是出了故障。

**关键细节：** `bufio.Scanner` 是另一种选择，它默认把令牌上限设为
`bufio.MaxScanTokenSize`（64 KiB），遇到更长的内容会静默停止。`ReadString` 没有
这样的限制，在这里更好，而在对端怀有恶意时则更糟。

**另见：** tcp1（一次交换）· tcp3（多个连接）· binary3（长度前缀分帧）·
[本章](../README.md)

**参考资料**

- pkg.go.dev — bufio.Reader: https://pkg.go.dev/bufio#Reader
- RFC 9293 §3.1（TCP 是流）: https://www.rfc-editor.org/rfc/rfc9293
