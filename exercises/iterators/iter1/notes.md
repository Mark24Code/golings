## iter1 — 惰性 Filter

```go
func Filter[V any](seq iter.Seq[V], keep func(V) bool) iter.Seq[V] {
    return func(yield func(V) bool) {
        for v := range seq {
            if !keep(v) {
                continue // 丢弃它
            }
            if !yield(v) {
                return // 消费者停止了
            }
        }
    }
}
```

**为什么可行**

- `Filter` 接收一个迭代器并返回一个迭代器，遍历源并只重新 yield 通过谓词的值。
  有问题的版本会 yield 每个元素，所以什么都没过滤掉。

**底层原理**

- 什么都不会物化。`Filter` 只在消费者请求下一个值时计算一个值，所以
  `Filter(hugeSeq, …)` 在被 range 之前不产生任何开销——并且消费者中的 `break`
  会在中途停止源。

**常见错误**

- 只保护谓词而忘记 `yield` 的结果。两个检查都必不可少：`keep` 决定转发什么，
  `yield` 的 `false` 决定是否继续生产。

**关键细节：** `slices.Values(s)` 把切片变成一个 `Seq`，`slices.Collect(seq)` 把
它排空回一个切片——这是本练习所处流水线的两端。

**另见：** iter2（`Seq2`）· iter3（投影）· modern3（编写协议）· generics4（急切
求值的等价物）· [本章](../README.md)

**参考资料**

- pkg.go.dev — iter.Seq：https://pkg.go.dev/iter#Seq
- Go 博客 — 基于函数类型的 range：https://go.dev/blog/range-functions
