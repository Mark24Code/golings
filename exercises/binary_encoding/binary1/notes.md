## binary1 — 一个固定头部，大端序

```go
var buf [HeaderSize]byte
if _, err := io.ReadFull(r, buf[:]); err != nil {
    return Header{}, err
}
h := Header{
    ID:    binary.BigEndian.Uint16(buf[0:2]),
    Flags: binary.BigEndian.Uint16(buf[2:4]),
    // …
}
```

**为什么可行**

- 固定头部就是一张字节偏移表。每个字段都有已知的位置和已知的宽度，所以解码就是
  切片加上 `binary.BigEndian.Uint16`。没有任何自描述信息，这正是它快速的原因，
  也正是偏移差了两字节时你会得到一个看似合理的错误数字而不是错误的原因。

**底层原理**

- **大端序即网络字节序**（RFC 1700），最高有效字节在前，几乎每个网络协议都使用它，
  而你拥有的几乎每个 CPU 都是小端序。`binary.BigEndian` 是一个带方法的
  `struct{}`，所以移位会被内联——这层抽象没有任何开销。

**常见错误**

- 使用 `io.Read` 而不是 `io.ReadFull`。一次 `Read` 合法地可能只返回十二字节头部
  中的三个字节，而忽略返回计数的代码会解码缓冲区剩余部分里碰巧存在的内容。
  `ReadFull` 还划出了那个重要的区别：`io.EOF` 表示"什么都没有"，
  `io.ErrUnexpectedEOF` 表示"有内容但被截断了"。

**关键细节：** `binary.Read(r, binary.BigEndian, &h)` 通过一次调用填充结构体，
代价是反射，以及你的结构体布局成为线上格式。当线上的格式新增一个字段而你的结构体
没有时，显式偏移依然能工作。

**另见：** binary2（这个头部内部的标志位）· binary3（分帧）·
stdlib_essentials2（`io`）· [本章](../README.md)

**参考资料**

- pkg.go.dev — encoding/binary: https://pkg.go.dev/encoding/binary
- RFC 1035 §4.1.1（明确命名的这个头部）: https://www.rfc-editor.org/rfc/rfc1035#section-4.1.1
