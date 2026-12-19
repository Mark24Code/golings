## modern1 — 内置的 min、max、clear

```go
func bounds(a, b, c int) (lo, hi int) {
    return min(a, b, c), max(a, b, c)
}

func wipe(m map[string]int) { clear(m) }
```

**为什么可行**

- Go 1.21 新增了 `min`、`max` 和 `clear` 作为**内置函数**——无需 import，并且它们
  适用于任何有序类型（包括字符串），接受两个或更多参数。

**底层原理**

- `clear` 有两种值得分清楚的行为。对**映射**，它删除每个条目，留下一个可用的空
  映射。对**切片**，它把每个元素置零，并保持**长度不变**——要清空切片，你仍然
  要写 `s = s[:0]`。

**常见错误**

- 仍在发布手写的 `func maxInt(a, b int) int`。每个代码库都有一个（通常有好几个，
  每种类型一个）；这些内置函数取代了它们全部，并且是泛型的，无需繁琐的语法。

**关键细节：** 这些是像 `len` 和 `append` 一样的语言内置函数，不是某个包里的函数
——所以它们无法被 import 遮蔽，但它们*可以*被名为 `min` 的局部变量遮蔽，此时它就
不再能作为函数被调用，会静默地无法编译。

**另见：** modern2 · maps1（映射基础）· slices1 · generics2（`cmp.Ordered`，用
约束表达的同一思想）· [本章](../README.md)

**参考资料**

- Go 1.21 发布说明：https://go.dev/doc/go1.21#language
- pkg.go.dev — builtin：https://pkg.go.dev/builtin#min
