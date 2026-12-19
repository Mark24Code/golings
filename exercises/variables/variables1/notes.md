## variables1 — 变量需要一个名字

```go
var x = 5
fmt.Printf("x has the value %d", x)
```

**为什么可行**

- `var = 5` 是语法错误：`var` 必须把值绑定到一个**名字**上。`var x = 5`
  声明了 `x`，并让 Go 从初始化值**推断**其类型（`int`）。

**常见错误**

- 习惯性地把类型也写出来 —— `var x int = 5`。它能编译，但对于已经隐含类型
  的字面量来说类型是冗余的，`gofmt` 的配套 linter 会指出它。

**关键细节：**有四种声明形式，它们构建同一个变量：
`var x int`（零值）、`var x int = 5`、`var x = 5`（类型推断）以及
`x := 5`（短形式，仅限函数内）。类型推断读取的是*初始化值*，因此
`var x = 5` 是 `int`，而 `var x = 5.0` 是 `float64`。

**另见：**variables2（`:=`）· variables3（无类型、无值）·
primitive_types5（真正的类型名）· [本章](../README.md)

**参考资料**

- Go 规范 — 变量声明：https://go.dev/ref/spec#Variable_declarations
- Go by Example — 变量：https://gobyexample.com/variables
