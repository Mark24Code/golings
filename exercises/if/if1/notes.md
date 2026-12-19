## if1 — 返回较大的值

```go
func bigger(a int, b int) int {
    if a > b {
        return a
    }
    return b
}
```

**为什么可行**

- `if` 处理一种情况并返回；到达最后一行的就是另一种情况。不需要 `else`，
  也不应该写。

**常见错误**

- 想用三元运算符。Go 没有——`a > b ? a : b` 无法编译。自 Go 1.21 起，
  正好为此提供了内置函数：`return max(a, b)`。

**关键细节：** 每条路径都必须返回。把第二个 `return` 包在 `else` 中
也能编译，但平铺的版本是本项目的风格：处理特殊情况，离开，让主路径
沿左侧边距保持不缩进。

**另见：** if2（链式条件）· switch3（分支多于两个时）· [章节](../README.md)

**参考资料**

- Effective Go — If：https://go.dev/doc/effective_go#if
- pkg.go.dev — builtin.max：https://pkg.go.dev/builtin#max
