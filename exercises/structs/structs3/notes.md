## structs3 — 挂载方法

```go
func (p Person) FullName() string {
    return p.firstName + " " + p.lastName
}
```

**为什么可行**

- 接收者 `(p Person)` 把函数绑定到类型上，因此可以像 `person.FullName()` 这样
  调用。函数体读取两个字段并用单个空格连接——测试固定了确切的字符串，
  少一个空格就会失败。

**常见错误**

- 在循环中这样拼接字符串。每个 `+` 都会分配一个新字符串，所以连接 n 段会复制
  O(n²) 字节。两个操作数没问题；循环中应使用 `strings.Builder` 或
  `strings.Join`。

**关键细节：** 这里**值接收者**是合适的，因为该方法只读取。当方法修改结构体
或结构体大到复制有成本时，使用指针接收者——并且要在整个类型上一致地使用指针接收者，
因为这个选择还决定了什么能实现接口。

**另见：** methods1（值接收者 vs 指针接收者） · interfaces2（`String()`） ·
strings1（构建字符串） · [本章](../README.md)

**参考资料**

- Go spec — Method declarations: https://go.dev/ref/spec#Method_declarations
- Effective Go — Pointers vs. Values: https://go.dev/doc/effective_go#pointers_vs_values
