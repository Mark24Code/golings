## slices3 — append 返回新的切片

```go
func addPeter(names []string) []string {
    return append(names, "Peter")
}
```

**为什么可行**

- `append` 接受切片加上要添加的值，并**返回**结果。它无法就地表修改
  调用者的头，所以返回值就是答案 ——
  忽略它就会完全丢失这次追加。

**底层原理**

- 如果底层数组有空闲容量，`append` 会写入其中，并返回一个位于
  *同一*数组之上、`len+1` 的头。如果没有，它会分配一个更大的数组，
  复制每个元素，并返回位于**新**数组之上的头。
  这就是为什么追加有时会改变兄弟切片、有时不会。

**常见错误**

- 把 `append(s, x)` 当语句写，或者写了 `s2 := append(s, x)` 然后
  以为 `s` 也变了。应当写 `s = append(s, x)`。在函数内部，append
  也不会扩展调用者的切片 —— 应当返回它，正如这个练习所做。

**关键细节：** 增长是摊还 O(1) 的 —— 运行时大致将小切片容量翻倍 ——
但每次重新分配都会复制。当最终大小已知时，
`make([]T, 0, n)` 可以消除所有中间复制。

**另见：** slices1（`len` 与 `cap`）· slices2（共享底层数组）·
morefn2（把切片展开到可变参数调用中）· [本章](../README.md)

**参考资料**

- Go 博客 — the mechanics of 'append': https://go.dev/blog/slices
- src/runtime/slice.go — `growslice`: https://github.com/golang/go/blob/master/src/runtime/slice.go
