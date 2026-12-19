## primitive_types5 — 使用 Go 真实的数值类型名

```go
var n1 int = 101
var n2 float64 = 0.99
```

**为什么可行**

- `integer` 和 `float` 不是 Go 的类型。真实的名字是 `int`（带有定长
  变体 `int8/16/32/64`）、无符号的 `uint…` 家族，以及 `float32` /
  `float64`。

**底层原理**

- `int` 是与平台相关的（现代目标上为 64 位），并且即使宽度相同，它也是
  与 `int64` **不同的类型** —— 在一个需要另一个的地方传值仍然需要转换。
  Go 从不隐式转换数值类型，且 `T(v)` 转换会静默截断：`byte(300)` 是 44。

**常见错误**

- 到处使用定长类型。`int` 适合循环计数器、长度和 ID；定长名称用于
  线格式、文件布局，以及宽度是契约一部分的地方。

**关键细节：** 无类型常量是让这种严格性变得可承受的例外 ——
`var f float64 = 3` 能工作是因为 `3` 还没有类型。一旦值存于变量中，
它的类型就固定了，转换就变得显式。

**另见：** primitive_types4（`byte`/`rune`）· typealias1（定义类型与
别名）· [本章](../README.md)

**参考资料**

- Go 规范 — 数值类型: https://go.dev/ref/spec#Numeric_types ·
  转换: https://go.dev/ref/spec#Conversions
- Go 博客 — 常量: https://go.dev/blog/constants
