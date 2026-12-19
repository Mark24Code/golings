## slices2 — [low:high] 不包含 high

```go
func lastTwo(names [4]string) []string {
    return names[2:4] // 索引 2 和 3
}
```

**为什么可行**

- 切片取 `low` **包含**、`high` **排除**，所以 `[2:4]` 产生两个元素，
  `high-low` 始终是长度。`names[2:3]` 只会给出一个。

**底层原理**

- 对数组切片会产生一个指向**该数组**的切片头 —— 不发生复制。
  如果数组可寻址，写 `lastTwo(names)[0] = "X"` 会改变 `names[2]`，
  而且返回的切片只要还存在，就会让整个数组保持存活。

**常见错误**

- 把 4 元素值上的 `[2:4]` 读作越界。上界可以等于长度（事实上可以达到
  *容量*）—— 它命名的是你想要的最后一个元素之后的位置。

**关键细节：** 两个边界都是可选的。`s[:n]` 从 0 开始，`s[n:]` 到
末尾结束，`s[:]` 是整体 —— 这是获得数组切片时的通常写法。

**另见：** slices1（len 与 cap）· slices4（越界边界）·
strings2（按字节而不是按字符切片）· [本章](../README.md)

**参考资料**

- Go 规范 — 切片表达式: https://go.dev/ref/spec#Slice_expressions
- Go 博客 — Go Slices: usage and internals: https://go.dev/blog/slices-intro
