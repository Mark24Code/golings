## interfaces4 — 接口通过嵌入组合

```go
func (b *Buffer) Write(s string) { b.data += s }
func (b *Buffer) Read() string   { return b.data }

// ReadWriter 嵌入 Reader + Writer；*Buffer 同时拥有两者从而满足它。
```

**为什么可行**

- 接口可以嵌入其他接口；结果是它们方法的**并集**。实现 `Read` 和 `Write`，
  `*Buffer` 就自动满足 `ReadWriter` —— 同样无需任何声明。

**底层原理**

- 嵌入是编译期的展平，而非委托：`ReadWriter` 的方法集恰好是 `{Read, Write}`。
  这正是 `io.ReadWriter`、`io.ReadCloser` 和 `io.ReadWriteSeeker` 由单方法
  的 `io.Reader` 和 `io.Writer` 构建的方式。

**常见错误**

- 在 `Buffer` 上实现方法却传入 `Buffer` 值。使用**指针接收者**时只有
  `*Buffer` 拥有这些方法，因此 `useRW(b)` 失败而 `useRW(&b)` 成功 ——
  又是方法集规则，也是 Go 中最常见的接口错误消息。

**关键细节：**同样的技巧也适用于结构体：在结构体中嵌入一个接口*字段*，通过
委托使结构体获得那些方法，这正是测试伪造实现覆盖大接口中的一个方法、并把
其余方法留给 panic 的实现方式。

**另见：**interfaces1 · methods1（方法集）· structs2（结构体嵌入）·
mock2（以此方式构建的伪造实现）· [本章](../README.md)

**参考资料**

- Go 规范 — 接口类型（嵌入）：https://go.dev/ref/spec#Embedded_interfaces
- pkg.go.dev — io.ReadWriter：https://pkg.go.dev/io#ReadWriter
