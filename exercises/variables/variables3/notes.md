## variables3 — 声明需要类型或值

```go
var x int
fmt.Printf("x has the value %d", x)
```

**为什么可行**

- 单独的 `var x` 没有给 Go 任何可推断的信息。请提供**类型**
  （`var x int`）**或**初始化值（`var x = 0`）。只给出类型时，`x` 取其
  **零值** —— 对 `int` 则是 `0`。

**底层原理**

- 零值不是约定，而是保证：分配的内存在你看到之前已被清零。指针、切片、
  映射、通道、函数和接口的零值是 `0`、`false`、`""` 和 `nil`。这就是
  `var buf bytes.Buffer` 和 `var mu sync.Mutex` 无需构造函数即可使用的原因。

**常见错误**

- 把零值解读为“未设置”。`0` 和 `""` 是真实的值 —— 持有它们的结构体字段无法
  告诉你是否有人赋过值。当这种区分很重要时，使用指针，或在映射上使用逗号 ok
  形式。

**关键细节：**未使用的局部变量在 Go 中是**编译错误**，而不是警告 ——
因此你从未读取的声明必须删除，或赋值给 `_`。

**另见：**variables1 · maps1（逗号 ok 与零值）·
primitive_types1（bool 的零值）· [本章](../README.md)

**参考资料**

- Go 规范 — 零值：https://go.dev/ref/spec#The_zero_value
- Go by Example — 变量：https://gobyexample.com/variables
