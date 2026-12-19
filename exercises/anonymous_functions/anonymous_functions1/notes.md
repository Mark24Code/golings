## anonymous_functions1 — 用参数调用字面量

```go
func(name string) {
    fmt.Printf("Hello %s", name)
}("Gopher")
```

**为什么可行**

- 函数字面量声明了一个参数，所以调用它需要匹配的参数。末尾的 `("Gopher")` 就是
  调用——没有它，字面量只是一个没人使用的值，编译器会指出这一点。

**常见错误**

- 完全去掉括号，期望函数体运行。字面量本身是一个函数类型的表达式；Go 没有裸表达式
  语句，所以会以 "evaluated but not used" 失败。

**关键细节：** 立即调用字面量在 Go 中很少见。你实际会写的形式是把它赋给变量、
传递它（`sort.Slice`、`http.HandleFunc`）、返回它，或者启动它——
`go func(){…}()` 和 `defer func(){…}()` 是同一语法前面加一个关键字。

**另见：** anonymous_functions2（匹配签名） ·
anonymous_functions3（闭包） · defer1 · [本章](../README.md)

**参考资料**

- Go spec — Function literals: https://go.dev/ref/spec#Function_literals
- Effective Go — Function literals: https://go.dev/doc/effective_go#func_literals
