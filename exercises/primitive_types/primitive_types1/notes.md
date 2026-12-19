## primitive_types1 — bool 只是一个可以重新赋值的值

```go
storeIsOpen := true
// ...第一次检查执行...
storeIsOpen = false
// ...现在 !storeIsOpen 检查执行...
```

**为什么可行**

- 商店一开始是开着的，所以第一个 `if storeIsOpen` 会触发。为了让
  第二次检查（`if !storeIsOpen`）也触发，你在两者之间重新赋值
  `storeIsOpen = false`。

**常见错误**

- 像坏掉的版本那样，把 `storeIsOpen` 单独写在一行。Go 没有裸表达式
  语句：值必须被使用、赋值或调用。编译器会说
  `storeIsOpen (variable of type bool) is not used`。

**关键细节：** `bool` 恰好有两个值，且**没有隐式转换**。`0`、
`""` 和 `nil` 都不是假值，`1` 也不是真值 —— `if` 条件必须是真正的
`bool`。这就是为什么惯用法是 `if err != nil`，而不是 `if err`。

**另见：** if1（条件）· variables3（零值 `false`）·
[本章](../README.md)

**参考资料**

- Go 规范 — 布尔类型: https://go.dev/ref/spec#Boolean_types
- Go by Example — 值: https://gobyexample.com/values
