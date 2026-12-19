## modern3 — 编写迭代器函数

```go
func countUp(n int) iter.Seq[int] {
    return func(yield func(int) bool) {
        for i := 1; i <= n; i++ {
            if !yield(i) {
                return // 消费者停止了
            }
        }
    }
}
```

**为什么可行**

- Go 1.23 允许 `for range` 驱动一个形状为 `func(yield func(V) bool)` 的函数——
  这正是 `iter.Seq[int]`。调用 `yield` 会把一个值交给循环体。

**底层原理**

- 编译器把 `for v := range countUp(3)` 重写为对你函数的调用，把**循环体本身**作为
  `yield` 传入。控制权来回传递：迭代器调用循环体，循环体返回 `true` 表示继续。
  没有 goroutine，没有通道，每个元素没有分配。

**常见错误**

- 忽略 `yield` 的返回值。`false` 表示消费者离开了——`break`、`return`、错误路径
  ——而继续 yield 的迭代器会 panic 并报
  `range function continued iteration after loop body exit`。

**关键细节：** 这取代了过去暴露序列的三种旧方式：构建整个切片、交出一个通道
（一个 goroutine，如果消费者提前离开还会泄漏），或者一个定制的 `Next()`/`Err()`
接口。

**另见：** iter1（组合迭代器）· iter4（`iter.Pull`）·
anonymous_functions3（闭包）· [本章](../README.md)

**参考资料**

- Go 博客 — 基于函数类型的 range：https://go.dev/blog/range-functions
- pkg.go.dev — iter：https://pkg.go.dev/iter
