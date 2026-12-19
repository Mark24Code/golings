## variables2 — 先声明再赋值

```go
x := 5
fmt.Printf("x has the value %d", x)
```

**为什么可行**

- `x = 5` 向从未声明的 `x` 赋值 → 编译错误。`:=` 一步完成**声明与赋值**，
  因此 `x` 现在存在了。

**常见错误**

- 在包级别使用 `:=`。文件的顶层只接受声明，因此包级变量总是写成
  `var x = 5`。`:=` 是函数体中的形式。

**关键细节：**`:=` 左侧必须引入**至少一个新变量**。这就是为什么
`v, err := f()` 之后跟着 `w, err := g()` 是合法的 —— `w` 是新的，`err`
只是被赋值。当没有新名字时，去掉冒号。

**另见：**variables1（`var` 形式）· variables4（`:=` 何时遮蔽而非赋值）·
[本章](../README.md)

**参考资料**

- Go 规范 — 短变量声明：https://go.dev/ref/spec#Short_variable_declarations
- Go by Example — 变量：https://gobyexample.com/variables
