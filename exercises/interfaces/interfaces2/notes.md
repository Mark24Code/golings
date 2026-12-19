## interfaces2 — 实现 fmt.Stringer

```go
func (p Point) String() string {
    return fmt.Sprintf("(%d, %d)", p.X, p.Y)
}

var _ fmt.Stringer = Point{} // 编译期满足性检查
```

**为什么可行**

- `fmt.Stringer` 是 `interface{ String() string }`。一旦 `Point` 拥有该
  方法，每个打印值的 `fmt` 动词 —— `%v`、`Print`、`Sprintf` —— 都会经由它，
  因此类型可以控制自己的呈现方式。

**底层原理**

- `fmt` 在运行时将每个参数分别对 `Stringer`（以及 `error` 和 `Formatter`）
  做类型断言，并调用找到的那个。没有预先注册任何东西；检查针对的是接口的
  类型字。

**常见错误**

- 在 `String()` 内部格式化接收者本身。`fmt.Sprintf("%v", p)` 会再次调用
  `String()` 并递归，直到栈耗尽。应像这里一样格式化**字段**，或先转换为
  底层类型。

**关键细节：**`var _ fmt.Stringer = Point{}` 在运行时没有成本，并将未来的
重构变成编译错误。注意接收者形式很重要：如果写成
`func (p *Point) String()`，断言需要 `&Point{}`，而对*值*调用
`fmt.Println(p)` 就不会使用它。

**另见：**interfaces1 · typealias2（命名浮点类型上的相同方法）·
enums2（为常量实现 `String()`）· methods1（方法集）·
[本章](../README.md)

**参考资料**

- pkg.go.dev — fmt.Stringer：https://pkg.go.dev/fmt#Stringer
- Go 规范 — 接口类型：https://go.dev/ref/spec#Interface_types
