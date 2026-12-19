## iter3 — 把 Seq2 投影为 Seq

```go
func valuesOf[K, V any](seq iter.Seq2[K, V]) iter.Seq[V] {
    return func(yield func(V) bool) {
        for _, v := range seq {
            if !yield(v) {
                return
            }
        }
    }
}

slices.Collect(valuesOf(maps.All(m)))
```

**为什么可行**

- `slices.Collect` 接收 `iter.Seq[V]`，而不是 `iter.Seq2[K, V]`。`valuesOf` 遍历
  这些对并只重新 yield 值的那一半，产生 `Collect` 接受的单值迭代器。

**底层原理**

- 在适配器内部遍历 `Seq2` 会得到两部分；用 `_` 丢弃键就是执行投影。适配器保持
  惰性——它仍然只是一个等待被调用的函数。

**常见错误**

- 去用 `maps.Values(m)`，然后惊讶适配器居然存在。它确实为映射而存在——但一般情况
  （任何 `Seq2`，包括你自己代码产生的那个）需要这个三行投影，这正是值得学会写它的
  原因。

**关键细节：** 同样的形状可以给你 `keysOf`（yield `k`）、一个交换
（`yield(v, k)`），或者对成对值做过滤。`Seq` 与 `Seq2` 之间的适配器是迭代器流水线
的结缔组织。

**另见：** iter1（`Filter`）· iter2（成对顺序）· mapspkg1（`maps.Keys` /
`maps.Values`）· [本章](../README.md)

**参考资料**

- pkg.go.dev — slices.Collect：https://pkg.go.dev/slices#Collect
- pkg.go.dev — maps.All：https://pkg.go.dev/maps#All
