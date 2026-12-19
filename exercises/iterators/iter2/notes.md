## iter2 — Seq2 按顺序产出成对值

```go
func Enumerate(s []int) iter.Seq2[int, int] {
    return func(yield func(int, int) bool) {
        for i, v := range s {
            if !yield(i, v) { // 索引在前，值在后
                return
            }
        }
    }
}
```

**为什么可行**

- `iter.Seq2[K, V]` 就是 `func(yield func(K, V) bool)`——每一步两个值，例如遍历
  映射或切片的索引/值。`Enumerate` 必须把索引作为第一个参数 yield，才能匹配
  `for i, v := range Enumerate(s)`。

**底层原理**

- 顺序只由位置决定。`Seq2[int, int]` 无法区分索引和值，所以交换过的版本**完全能
  编译**，并且在调用点产生无意义的结果——只有测试能抓住这类 bug。

**常见错误**

- 假定 `Seq2` 一定是键/值。它可以是生产者定义的任何一对：索引/元素、键/值，或
  值/错误——最后一种正是迭代器报告失败的方式，因为协议本身没有错误通道。

**关键细节：** 当两部分类型相同时，在签名中命名它们（
`func Enumerate(s []int) iter.Seq2[int, int]`，并加文档注释说明哪个是哪个）——编译器
不会替你完成这件事。

**另见：** iter1（`Seq`）· iter3（`Seq2` → `Seq`）· range2（遍历映射）·
[本章](../README.md)

**参考资料**

- pkg.go.dev — iter.Seq2：https://pkg.go.dev/iter#Seq2
- pkg.go.dev — maps.All：https://pkg.go.dev/maps#All
