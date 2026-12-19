## primitive_types2 — 先声明字符串再格式化

```go
who := "Gopher"
fmt.Printf("Hello, %s\n", who)
```

**为什么可行**

- `who` 在 `Printf` 中被使用，但从未被声明。用 `who := "Gopher"`
  声明它，就给了 `%s` 可以替换的内容。

**常见错误**

- 以为动词不匹配是编译错误。并不是 —— `fmt` 接受 `...any`，所以用
  `%d` 配合字符串能编译，运行时会打印 `%!d(string=Gopher)`。
  `go vet` 能捕获常见情况，这就是本仓库的 lint 步骤会运行它的原因。

**关键细节：** 让动词与类型匹配 —— `%s` 字符串，`%d` 整数，`%t`
布尔，`%f` 浮点，`%q` 带引号的字符串（查看多余空白最快的方法），
`%v` 任意值，`%T` 值的类型。

**另见：** primitive_types3（两个动词，两个参数）· strings1 ·
[本章](../README.md)

**参考资料**

- pkg.go.dev — fmt: https://pkg.go.dev/fmt
- Go by Example — 字符串格式化: https://gobyexample.com/string-formatting
