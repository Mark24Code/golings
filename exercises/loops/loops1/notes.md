## loops1：差一条件

```go
func sumTo(n int) int {
    total := 0
    for i := 1; i <= n; i++ {
        total += i
    }
    return total
}
```

**为什么可行**

- 循环必须对从 1 到并包括 `n` 的每个 `i` 运行。用
  `i < n` 时它会在 `n-1` 之后停止。

**常见错误**

- 从 `i := 0` 开始并保持 `i < n`。这样也会运行 `n` 次，但加的是
  0 到 `n-1`，所以 `sumTo(4)` 仍然是 6。

**关键细节：** 从边界来读循环。第一次迭代时 `i` 是什么，
最后一次又是多少？如果两者都符合你的预期，中间部分通常
自然就对了。

**另见：** loops2 · range1 · [章节](../README.md)

**参考资料**

- Go 语言之旅，For：https://go.dev/tour/flowcontrol/1
