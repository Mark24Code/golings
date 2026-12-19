## enums2 — 给常量赋予名字

```go
func (c Color) String() string {
    switch c {
    case Red:
        return "Red"
    case Green:
        return "Green"
    case Blue:
        return "Blue"
    }
    return fmt.Sprintf("Color(%d)", int(c))
}
```

**为什么可行**

- `String() string` 满足了 `fmt.Stringer`，因此 `fmt.Println(Red)` 会打印 `Red`
  而不是 `0`。该方法位于具名类型上，这正是首先声明 `type Color int` 的理由。

**底层原理**

- `fmt` 会对每个参数做针对 `Stringer` 的类型断言，存在时就调用它。
  请使用**值接收者**：如果用 `func (c *Color) String()`，打印 `Color`
  值时不会用到它，因为该方法只属于 `*Color`。

**常见错误**

- 对未处理的值返回 `""`，或者在兜底分支中用 `%v` 格式化接收者。
  前者掩盖 bug；后者会再次调用 `String()`，不断递归直到栈溢出。
  在兜底分支中要转换——用 `int(c)`。

**关键细节：** 编译器**不会**检查穷尽性。添加第四种颜色不会破坏这个 switch
或任何其他 switch；`exhaustive` linter 可补上这项检查，而当列表变长时，
`stringer`（`//go:generate stringer -type=Color`）可以替你写出该方法。

**另见：** enums1（`iota`）· interfaces2（`Stringer`）· typealias2（浮点类型上的
同一方法）· [章节](../README.md)

**参考资料**

- pkg.go.dev — fmt.Stringer：https://pkg.go.dev/fmt#Stringer
- pkg.go.dev — stringer：https://pkg.go.dev/golang.org/x/tools/cmd/stringer
