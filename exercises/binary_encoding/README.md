# 二进制编码

文本格式会告诉你它包含什么；二进制格式不会。线上的头部是位于已知偏移处的一段固定
字节，你能解码出什么，完全取决于你是否与发送方就**宽度**、**字节序**和**位置**
达成一致。只要弄错一个，你不会得到错误——你会得到一个看似合理的错误数字。

本章涉及 `encoding/binary`、位运算，以及让这一切安全的两套 `io` 接口：
用于流的 `io.ReadFull` 和用于文件的 `io.ReaderAt`。

## 1. 固定头部与网络字节序

```go
var buf [12]byte
if _, err := io.ReadFull(r, buf[:]); err != nil {
    return Header{}, err
}
id := binary.BigEndian.Uint16(buf[0:2])
```

`binary1`。**大端序即网络字节序**——最高有效字节在前——几乎每个网络协议都使用它，
而你拥有的几乎每个 CPU 都是小端序。`binary.BigEndian` 是一个零大小的类型，其方法
会编译成移位操作，因此指明字节序在运行时没有任何开销，并且能预防那种在你从左到右
阅读十六进制转储时永远不会暴露的 bug。

```
   偏移  0     2     4     6     8    10    12
           ├─────┼─────┼─────┼─────┼─────┼─────┤
           │  ID │flags│  qd │  an │  ns │  ar │
           └─────┴─────┴─────┴─────┴─────┴─────┘
             u16   u16   u16   u16   u16   u16      全部为大端序
```

`io.ReadFull` 不是可选项。一次 `Read` 可能只返回十二字节头部中的三个字节，而且它能
区分两种结束情形：`io.EOF` 表示"什么都没有"，`io.ErrUnexpectedEOF` 表示"有内容
但被截断了"。

`binary.Read(r, binary.BigEndian, &h)` 通过一次反射调用填充整个结构体。方便，但更慢，
而且它让你的 Go 结构体布局成为线上协议契约的一部分——显式偏移更经得起时间考验。

## 2. 位域：移位与掩码

```go
Opcode: uint8(w >> 11 & 0xf),      // 读：先右移，再按宽度掩码
w |= uint16(f.Opcode&0xf) << 11    // 写：先按宽度掩码，再左移
```

`binary2`。当一个字段比一个字节还窄时，它的地址由*移位*和*宽度*决定：

```
    位 15                                          位 0
      │                                                │
      ▼                                                ▼
     ┌──┬──────────────┬──┬──┬──┬──┬──────────┬────────────┐
     │QR│    opcode    │AA│TC│RD│RA│  z (3)   │ rcode (4)  │
     └──┴──────────────┴──┴──┴──┴──┴──────────┴────────────┘
      1        4         1  1  1  1     3            4       位
```

掩码是人们常会跳过的部分，因为省略它在一段时间内都能工作——直到某个值溢出其字段
并破坏相邻字段。Go 有意不提供 C 风格的位域语法：C 把布局留给实现定义，而显式的移位
既可移植又可读。

## 3. 长度前缀分帧

```go
n := binary.BigEndian.Uint32(lenBuf[:])
if n > MaxFrame {
    return nil, fmt.Errorf("%w: %d bytes", ErrFrameTooLarge, n)
}
payload := make([]byte, n)
_, err := io.ReadFull(r, payload)
```

`binary3`。这是 `net_tcp` 分帧问题的另一种答案，也是二进制协议采用的答案——
当负载中可能出现任意字节值时，分隔符是不安全的。

安全说明正是这个练习的重点：**长度来自网络**，所以在检查 `n` 之前执行
`make([]byte, n)` 会把四个字节的 `0xff` 变成一个四 GB 的分配。先进行边界检查。
这是一类真实的拒绝服务攻击：触发起来很便宜，防御起来也很便宜。

## 4. 使用 `io.ReaderAt` 随机访问

```go
offset := int64(n-1) * int64(pageSize)     // 页从 1 开始编号
sr := io.NewSectionReader(ra, offset, int64(size))
_, err := io.ReadFull(sr, page)
```

`binary4`。`io.Reader` 带有一个游标；`io.ReaderAt` 没有——它在绝对偏移处读取，
因此可以安全地从多个 goroutine 同时调用。这就是为什么每一种随机访问格式
（数据库、归档、磁盘镜像）都是针对它编写的。

`io.NewSectionReader` 把 reader 限制在一个区域内，因此针对 `io.Reader` 编写的
页解码器在物理上无法读到其页之外。

## 常见陷阱

- **始终指明字节序。** 网络格式用 `binary.BigEndian`。
- **用 `io.ReadFull`，而不是 `Read`。** 短读取是错误，而不是字节更少。
- **在分配之前，对任何来自外部的长度做边界检查。**
- **每个位域在读入和写出时都要按其宽度掩码。**
- **`io.EOF` 与 `io.ErrUnexpectedEOF`** — 正常结束与截断。调用方依赖这一区别。
- **`ReadAt` 可能返回短计数并伴有 nil 错误。** 把它包装起来。
- **保留位是为未来版本准备的**；应当保留它们，而不是清零。
- **`unsafe` 结构体转换不是捷径**——填充和主机字节序会让它在第一台不同的机器上
  就出错。

## 练习列表

- **binary1** — 解码（并重新编码）一个十二字节的大端序头部。
- **binary2** — 解包和打包一个 16 位字内的各个位域。
- **binary3** — 安全地从流中读取长度前缀帧。
- **binary4** — 使用 `io.ReaderAt` 在某个偏移处读取固定大小的页。

## 接下来去哪

这里的四种形态并非凭空发明。头部是 DNS 报文头部（byox 的 dns-server），标志字是其
第二个字段，长度前缀帧是 Kafka 和 BitTorrent 对等协议（25 和 19 个阶段），
而 100 字节的文件头部之后从 1 开始编号的页是 SQLite 数据库格式（9 个阶段）。
byox 的 git 课程正是在这套解码之上加入 zlib 和 SHA-1。

## 参考资料

- [pkg.go.dev: encoding/binary](https://pkg.go.dev/encoding/binary) ·
  [io.ReadFull](https://pkg.go.dev/io#ReadFull) ·
  [io.ReaderAt](https://pkg.go.dev/io#ReaderAt)
- [RFC 1035 §4.1.1](https://www.rfc-editor.org/rfc/rfc1035#section-4.1.1) —
  本章借用的头部和标志字
- [SQLite 文件格式](https://www.sqlite.org/fileformat.html) — 页从 1 开始编号，
  第 1 页带有 100 字节头部

**下一章：[process_control](../process_control/) →** — 从线上的字节到机器上的进程。
