## stdlib3 — slices 包

```go
func sortDesc(nums []int) []int {
    out := slices.Clone(nums)
    slices.Sort(out)
    slices.Reverse(out)
    return out
}
```

**为什么可行**

- `slices.Sort` 升序排列，`slices.Reverse` 将其反转——或者用一次调用
  `slices.SortFunc(out, func(a, b int) int { return cmp.Compare(b, a) })`。
  先 `Clone` 是为了保持调用者的切片不变。

**底层原理**

- `SortFunc` 的比较函数返回 **int**（负数、零、正数），而不是 `sort.Slice`
  要求的 `bool`。三路结果与 `cmp.Compare` 一致，让排序避免每一对的第二次
  比较。

**常见错误**

- 原地排序后直接返回，以为输入是安全的。`slices.Sort` 会修改传入的切片，
  而切片参数共享调用者的底层数组——所以没有 `Clone` 的话，调用者的数据也会
  被重新排序。

**关键细节：** `slices.Sort` **不是稳定排序**；`slices.SortStableFunc` 是。
该包还提供 `Contains`、`Index`、`Equal`、`BinarySearch`、`Max`/`Min`、
`Compact` 和 `Insert`——全都是泛型的，全都替代了人们过去手写的循环。

**另见：** slices3（`append` 与切片头）· mapspkg1（map 的同样拷贝陷阱）·
generics2（`cmp.Ordered`）· [本章](../README.md)

**参考资料**

- pkg.go.dev — slices: https://pkg.go.dev/slices
- pkg.go.dev — cmp.Compare: https://pkg.go.dev/cmp#Compare
