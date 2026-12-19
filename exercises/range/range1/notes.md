## range1 — 遍历切片

```go
for _, v := range evenNumbers {
    fmt.Printf("%d is even\n", v)
}
```

**为什么可行**

- 遍历切片每次迭代会产生两个值——索引和元素的副本。这个循环只需要
  元素，所以用空白标识符 `_` 丢弃索引。

**常见错误**

- 想要值时却写了 `for v := range nums`。只有一个变量时你得到的是
  **索引**，而不是元素——在 `[]int` 上这是一种静默的逻辑 bug，因为
  两者都是 int，编译器什么也不会报错。

**关键细节：** 四种形式都合法，每一种的含义都不同：
`for i, v := range s`（都要）、`for i := range s`（索引）、
`for _, v := range s`（值），以及 `for range s`（都不要——只是重复
`len(s)` 次）。从 Go 1.22 起，`for i := range 5` 可以遍历整数，
不需要切片。

**另见：** range2（映射） · range3（过滤） · slices4（手动索引） ·
[本章](../README.md)

**参考资料**

- Go 规范 —— 带 range 子句的 for 语句：https://go.dev/ref/spec#For_range
- Go by Example —— 遍历内置类型：https://gobyexample.com/range-over-built-in-types
