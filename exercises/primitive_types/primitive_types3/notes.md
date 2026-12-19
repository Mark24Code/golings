## primitive_types3 — 每个格式化参数都必须存在

```go
who := "Gopher"
country := "India"
fmt.Printf("Hello, I am %s and live in %s\n", who, country)
```

**为什么可行**

- 格式字符串有两个 `%s` 动词，所以 `Printf` 需要两个已声明的参数。
  同时声明 `who` 和 `country` 就满足了它们。

**常见错误**

- 用眼睛相信参数个数。`Printf` 是可变参数的（`a ...any`），所以
  个数错误是*运行时*的产物，而不是构建失败：太少会打印
  `%!s(MISSING)`，太多会附加 `%!(EXTRA string=India)`。

**关键细节：** 动词是**从左到右**填充的，每个对应一个参数，所以
顺序和个数同样重要。`Println` 不需要这些 —— 它直接接受值并在它们
之间放空格，对于快速输出通常更好的选择。

**另见：** primitive_types2（动词）· [本章](../README.md)

**参考资料**

- pkg.go.dev — fmt: https://pkg.go.dev/fmt
- Go by Example — 字符串格式化: https://gobyexample.com/string-formatting
