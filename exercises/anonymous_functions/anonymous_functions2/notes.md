## anonymous_functions2 — 字面量必须匹配类型

```go
var sayBye func(name string)

sayBye = func(name string) {
    fmt.Printf("Bye %s", name)
}
sayBye("Gopher")
```

**为什么可行**

- `sayBye` 被声明为 `func(name string)`，所以只有恰好接受一个 `string` 参数的
  字面量才能赋给它。有问题的版本赋了一个 `func()`，并引用了从未声明过的 `n`。

**深入理解**

- 函数类型是**结构性的**：按顺序的参数类型和结果类型。参数*名字*只是文档——
  `func(name string)` 和 `func(s string)` 是同一类型——这就是为什么修复关乎
  签名的形状，而不是措辞。

**常见错误**

- 以为未使用的变量是无害的。Go 拒绝声明后未使用的局部变量，所以赋了值却从未
  调用的 `sayBye` 仍然无法通过构建。

**关键细节：** 这正是函数在 Go 中成为一等公民的原因。因为类型就是签名，字面量
可以传到任何期望 `func(string)` 的地方——这是回调、中间件和 `http.HandlerFunc`
的基础。

**另见：** anonymous_functions1 · anonymous_functions3（捕获状态） ·
functions4（签名） · di3 · [本章](../README.md)

**参考资料**

- Go spec — Function types: https://go.dev/ref/spec#Function_types
- Go by Example — Closures: https://gobyexample.com/closures
