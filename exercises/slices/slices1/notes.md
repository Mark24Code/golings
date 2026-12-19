## slices1 — make 需要元素类型

```go
a := make([]int, 3, 10) // 长度 3，容量 10
fmt.Println(len(a), cap(a)) // 3 10
```

**为什么可行**

- `make` 从三个部分构建切片：**类型**（`[]int`）、长度，以及可选的
  容量。漏掉类型就没有任何东西可分配。

**底层原理**

- 结果是一个三字长的头 —— 指针、长度、容量 —— 位于一个包含 10 个
  零值 int 的底层数组之上。`len` 是你可以索引的范围（`a[3]` 会 panic）；
  `cap` 是 `append` 在必须分配新数组并复制之前能增长到的范围。

**常见错误**

- 混淆两个参数。`make([]int, 10)` 给出十个**零值元素**，而不是一个
  有十个空位的空切片。要“空但预分配”的形式是
  `make([]int, 0, 10)` —— 这能让 append 循环恰好只分配一次。

**关键细节：** 切片的零值是 `nil`，并且它可用 ——
`len`、`range` 和 `append` 都能用于它。对于空切片，优先使用
`var s []int` 而不是 `[]int{}`。

**另见：** slices3（`append` 与增长）· slices4（边界）·
maps1（用于 map 的 `make`）· [本章](../README.md)

**参考资料**

- Go 博客 — Go Slices: usage and internals: https://go.dev/blog/slices-intro
- Go 规范 — 创建切片、映射与通道: https://go.dev/ref/spec#Making_slices_maps_and_channels
