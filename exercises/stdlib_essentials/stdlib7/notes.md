## stdlib7 — omitzero 与 omitempty

```go
type Event struct {
    Name string    `json:"name"`
    At   time.Time `json:"at,omitzero"` // 以前是 omitempty
}
```

**为什么可行**

- `omitempty` 无法省略结构体——它没有“空结构体”的概念——所以零值
  `time.Time` 会被封送成 `"0001-01-01T00:00:00Z"`。`omitzero`（Go 1.24）
  会询问类型本身是否为零值，零值时间就会消失。

**底层原理**

- `omitempty` 比 Go 类型系统的大部分历史都古老：它会省略 `""`、`0`、
  `false` 以及 nil/空的 map、切片和指针——是一张固定清单。`omitzero` 则与
  类型的零值比较，当类型有 `IsZero() bool` 方法时使用它（`time.Time` 有）。

**常见错误**

- 用 `*time.Time` 达到同样的效果。指针确实对 `omitempty` 有效，代价是每个
  使用点都要做 nil 检查——`omitzero` 无需改变字段类型就能做到。

**关键细节：** 它们回答的是不同的问题。`omitempty` 适合“省略空切片”；
`omitzero` 适合“省略未设置的值”。一个空但非 nil 的切片是*空*的但不是
*零值*，所以两者可能不一致——请选用符合你意图的那一个。

**另见：** stdlib1（标签）· variables3（零值）· logingest1（带标签的
事件模型）· [本章](../README.md)

**参考资料**

- Go 1.24 release notes — encoding/json: https://go.dev/doc/go1.24#encoding-json
- pkg.go.dev — encoding/json: https://pkg.go.dev/encoding/json
