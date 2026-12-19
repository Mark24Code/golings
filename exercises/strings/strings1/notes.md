## strings1 — strings 包

```go
func slugify(s string) string {
    return strings.ReplaceAll(strings.ToLower(s), " ", "-")
}
```

**为什么可行**

- `ToLower` 将每个字母转为小写，`ReplaceAll` 把每个空格换成连字符。
  两者都**返回新字符串**——Go 字符串不可变，所以这个包里没有任何函数
  会修改输入。

**底层原理**

- 每次调用都会分配：字符串头是一个指针加一个长度，其背后的字节永远不能被写入，
  所以任何“修改”总是一个全新的缓冲区。两次调用意味着两次分配，在这里没问题，
  但在循环中就有影响了。

**常见错误**

- 在循环里用 `+=` 拼接字符串。每次 `+=` 都会复制整个已拼接的字符串，
  所以 n 次追加会复制 O(n²) 字节。使用 `strings.Builder`，
  它增长一个缓冲区并通过 `String()` 交出。

**关键细节：** 不区分大小写的*比较*请用 `strings.EqualFold(a, b)`
而不是 `ToLower(a) == ToLower(b)` ——没有分配，并且正确的 Unicode 折叠。

**另见：** strings2（字节与 rune）· primitive_types2（格式化动词）·
[章节](../README.md)

**参考资料**

- pkg.go.dev — strings：https://pkg.go.dev/strings ·
  strings.Builder：https://pkg.go.dev/strings#Builder
- Go by Example — 字符串函数：https://gobyexample.com/string-functions
