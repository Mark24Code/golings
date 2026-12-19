## slices4 — 保持在边界内

```go
names := []string{"John", "Maria", "Carl", "Peter"}
firstName := names[0]        // 原来是 names[3]
firstTwoNames := names[0:2]  // 原来是 names[5:10]
```

**为什么可行**

- 有效索引范围是 `0 … len-1`，切片边界范围是 `0 … cap`。`names[3]` 是
  "Peter"，不是 "John"，而 `names[5:10]` 完全超出了 4 元素的底层数组。

**底层原理**

- 索引检查依据**长度**，切片检查依据**容量** —— 这就是为什么
  `s[2:4]` 在 `len` 为 3 但 `cap` 为 5 的切片上可以合法。每次访问都做
  边界检查；只有当编译器能证明索引安全时，才会省略该检查。

**常见错误**

- 期望像某些语言那样得到静默的空结果或钳制。Go 会 panic：
  `index out of range [4] with length 4`，或
  `slice bounds out of range [:10] with capacity 4`。编译器能求值的
  常量索引反而会导致构建失败。

**关键细节：** panic 消息会同时指出出错的值*和*限制，所以它通常能
直接指向差一错误。在索引前检查 `len(s)`，或者使用 `range`，
可以完全避免这个问题。

**另见：** arrays1（从零开始的索引）· slices2（边界）·
range1（不带索引的遍历）· [本章](../README.md)

**参考资料**

- Go 规范 — 索引表达式: https://go.dev/ref/spec#Index_expressions ·
  切片表达式: https://go.dev/ref/spec#Slice_expressions
- Go by Example — 切片: https://gobyexample.com/slices
