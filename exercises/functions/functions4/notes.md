## functions4 — 声明函数返回什么

```go
func addNumbers(a int, b int) int {
    return a + b
}
```

**为什么可行**

- 有问题的版本在一个签名没有承诺任何东西的函数中写了 `return a + b`，
  所以值无处可去：`too many return values`。将结果类型写为 `int` 补全了契约。

**常见错误**

- 忘记**每条路径**都必须返回。一个有结果类型且只在 `if` 内部有 `return` 的函数
  会以 `missing return` 失败，即使你能看出循环总是会退出——编译器不会替你推理这些。

**关键细节：** 结果可以是多个，而且通常如此：`func divide(a, b int)
(int, error)` 是 Go 代替抛出异常时写的签名。结果也可以命名——
`func split(sum int) (x, y int)`——这能说明两个 `int` 的含义，并让 `defer`
在返回前调整它们。

**另见：** functions2 · errors1（`(T, error)` 对） · defer1（调整命名结果的
`defer`） · [本章](../README.md)

**参考资料**

- Go spec — Return statements: https://go.dev/ref/spec#Return_statements
- Effective Go — Multiple return values: https://go.dev/doc/effective_go#multiple-returns
