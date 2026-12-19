## mapspkg2 — maps.DeleteFunc

```go
func dropExpired(m map[string]int) {
    maps.DeleteFunc(m, func(k string, v int) bool { return v <= 0 })
}
```

**为什么可行**

- `maps.DeleteFunc` 遍历映射并删除谓词为
  真的每个条目——一趟、一行，取代先收集键再删除的循环。

**底层原理**

- 两步版本很大程度上只是民间说法：在 `range` **期间**删除
  在 Go 中一直是安全的，因为尚未到达的条目只是
  不会被产出。无论如何 `DeleteFunc` 更清晰，陈述的是意图而不是
  机制。

**常见错误**

- 收集了键然后忘记删除它们，这正是
  有缺陷的版本所做的——切片被构建后丢弃，映射
  没有变化。悄无声息，只有测试会注意到。

**关键细节：** 这个函数会修改调用者的映射，这正是此处的重点——
但这也意味着一个本应不动输入的“过滤”需要先
`maps.Clone`。该包还有 `Equal`（映射不能用 `==` 比较）、
`Copy`，以及迭代器桥接 `Keys`/`Values`/`All`。

**另见：** mapspkg1（`Clone`）· range2（遍历映射）· maps3 ·
[章节](../README.md)

**参考资料**

- pkg.go.dev — maps.DeleteFunc：https://pkg.go.dev/maps#DeleteFunc
- Go 1.21 发布说明：https://go.dev/doc/go1.21#maps
