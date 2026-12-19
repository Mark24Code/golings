## generics2 — 约束就是类型集

```go
type Number interface {
    ~int | ~float64
}

func addNumbers[T Number](n1, n2 T) T {
    return n1 + n2
}
```

**为什么可行**

- 约束是用作**类型集**的接口。`~int | ~float64` 同时允许两者，而函数体中
  `+` 合法，因为集合中的每个类型都支持它。把约束放宽到 `any`，同一个函数体
  就不再能编译。

**底层原理**

- `~int` 表示“**底层类型**为 `int` 的任何类型”，因此像
  `type Celsius float64` 这样的定义类型满足 `~float64`。没有波浪号时只有
  完全相同的预声明类型符合条件 —— 代码库中的所有领域类型都会被悄悄排除。

**常见错误**

- 忘记返回类型。`func addNumbers[T Number](n1, n2 T)` 没有承诺任何返回值，
  因此 `return n1 + n2` 无处可去 —— 与 functions4 相同的
  `too many return values`，只是抽象层级高了一级。

**关键细节：**Go 自带三种约束：`any`（一切类型）、`comparable`
（支持 `==` —— 映射键）以及 `cmp.Ordered`（数字和字符串 ——
`<`、排序、`min`/`max`）。先考虑使用它们，再考虑自己编写。

**另见：**generics1 · generics4（两个参数）· typealias1（为何 `~`
很重要）· [本章](../README.md)

**参考资料**

- Go 规范 — 通用接口（类型集）：https://go.dev/ref/spec#General_interfaces
- pkg.go.dev — cmp.Ordered：https://pkg.go.dev/cmp#Ordered
