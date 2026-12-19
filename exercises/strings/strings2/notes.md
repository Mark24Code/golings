## strings2 — 字节不是字符

```go
func charCount(s string) int {
    return utf8.RuneCountInString(s)
}
```

**为什么可行**

- `len(s)` 数的是**字节**。在 UTF-8 中一个字符可以是好几个字节——`é`
  占 2 个，`世` 占 3 个——所以 `len("héllo")` 是 6，`len("世界")` 也是 6。
  `utf8.RuneCountInString` 则解码并统计码点：5 和 2。

**底层原理**

- 字符串值是一个指针加一个长度，指向不可变的字节。`s[i]` 交还一个字节，
  不做解码（`"héllo"[1]` 是 195，`é` 的一半），而
  `for i, r := range s` 边走边解码——这就是为什么它的索引跳
  0, 1, 3, 4, 5，而不是每次加一。

**常见错误**

- 只为了调用 `len` 而用 `[]rune(s)` 转换。它能工作，但会解码并复制
  整个字符串；`RuneCountInString` 不用分配就能回答同一个问题。
  只有在需要按字符随机访问时才用 `[]rune`。

**关键细节：** “这段文本有多长？”有三个答案——字节、rune 和用户可见的字形。
甚至 rune 也不是最终的答案：带肤色修饰符的 emoji 是好几个 rune，
却渲染成一个字符。

**另见：** strings1（该包）· primitive_types4（`byte` 与 `rune`）·
range1（遍历集合）· [章节](../README.md)

**参考资料**

- Go 博客 — 字符串、字节、rune 和字符：https://go.dev/blog/strings
- pkg.go.dev — unicode/utf8：https://pkg.go.dev/unicode/utf8
