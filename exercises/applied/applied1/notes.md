## applied1 — 实现 sort.Interface

```go
func (a ByAge) Len() int           { return len(a) }
func (a ByAge) Less(i, j int) bool { return a[i].Age < a[j].Age }
func (a ByAge) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }

sort.Sort(ByAge(people))
```

**为什么可行**

- `sort.Sort` 需要三个方法，对数据其他方面一无所知。在**已定义切片
  类型**上实现它们，就能对任意集合排序——这是隐式接口满足在起作用。

**底层原理**

- 接收者是**值**，而 `Swap` 仍然会修改调用方的数据：`a` 是切片，所以
  副本共享同一个底层数组。这就是 pointers 章节中"复制的头部，共享的
  数据"规则，它在这里很有用，而不是令人意外。

**常见错误**

- 在 `Less` 中写 `<=`。契约要求严格弱序——`Less(i, i)` 必须为假——非严格
  比较可能让排序表现得反复无常，而不只是顺序古怪。

**关键细节：** 现代 Go 通常写成
`slices.SortFunc(people, func(a, b Person) int { return cmp.Compare(a.Age, b.Age) })`
——无需类型声明，每次比较也无需接口分派。注意约定是反过来的：
`sort.Interface` 需要 `bool`，`slices.SortFunc` 需要三路比较的 `int`。
两者都不是稳定的；`sort.SliceStable` 和 `slices.SortStableFunc` 才是。

**另见：** methods2（非结构体类型上的方法） · interfaces1 ·
stdlib3（`slices`） · applied2 · [本章](../README.md)

**参考资料**

- pkg.go.dev —— sort.Interface：https://pkg.go.dev/sort#Interface ·
  slices.SortFunc：https://pkg.go.dev/slices#SortFunc
