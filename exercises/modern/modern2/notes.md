## modern2 — 对整数 range

```go
func sumTo(n int) int {
    total := 0
    for i := range n { // i = 0, 1, ..., n-1
        total += i
    }
    return total
}
```

**为什么可行**

- Go 1.22 允许 `range` 直接接收一个整数：`for i := range n` 会让 `i` 从 0 运行
  到 `n-1`。不需要切片，不需要三子句循环，没有可能搞错的差一错误。

**常见错误**

- 期望它包含 `n`。上界是排他的，就像 Go 中其他所有 range 一样——`range 5` 产出
  0…4，这就是为什么 `sumTo(5)` 是 10 而不是 15。

**关键细节：** 不带变量的 `for range n` 就是“做这件事 n 次”的循环，而且对 0 或
负数 range 会运行零次——无需守卫。当需要不同的起点、步长或递减循环时，三子句形式
仍然是正确的。

**另见：** modern1 · range1（遍历集合）· morefn1（循环与递归）·
[本章](../README.md)

**参考资料**

- Go 1.22 发布说明：https://go.dev/doc/go1.22#language
- Go 规范 — 带 range 子句的 for 语句：https://go.dev/ref/spec#For_range
