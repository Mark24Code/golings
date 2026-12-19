## stdlib2 — io.Copy

```go
func readAll(r io.Reader) (string, error) {
    var buf bytes.Buffer
    if _, err := io.Copy(&buf, r); err != nil {
        return "", err
    }
    return buf.String(), nil
}
```

**为什么可行**

- `io.Copy(dst, src)` 从任意 `io.Reader` 流式复制到任意 `io.Writer`，直到
  reader 被耗尽。`bytes.Buffer` 两者都是，所以它可以接收复制并返回字符串。

**底层原理**

- `Copy` 使用固定 32 KB 的缓冲区，所以无论源有多大，内存占用都保持平稳——
  这与 `io.ReadAll` 不同，后者会把整个输入持有在内存中。它还会检查
  `WriterTo`/`ReaderFrom` 并让它们接管，这就是文件到套接字的复制能变成内核
  `sendfile` 的原因。

**常见错误**

- 把 `io.EOF` 当作失败。它是流的结束方式，而且 `Copy` 已经处理了它——
  `Copy` 返回的非 nil 错误是*真正*的问题。

**关键细节：** `io.Reader` 和 `io.Writer` 各自只有一个方法，而一切都使用
它们：文件、套接字、缓冲区、压缩器、哈希器、HTTP 响应体。在自己的函数中
接收这些接口，它们就能与所有这些配合工作——再加上测试中的
`strings.NewReader`。

**另见：** files2（流式读取行）· di1（把 `io.Writer` 作为依赖）·
http1（读取响应体）· [本章](../README.md)

**参考资料**

- pkg.go.dev — io.Copy: https://pkg.go.dev/io#Copy
- pkg.go.dev — io.Reader: https://pkg.go.dev/io#Reader
