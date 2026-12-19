## primitive_types4 — byte 保存的是字符的编码

```go
var b2 byte = 'a' // 'a' 是码点 97 的 rune 字面量
fmt.Println("representation for b2:", b2) // 打印 97
```

**为什么可行**

- `''`（空的）是非法 rune 字面量。像 `'a'` 这样的单引号字符是
  **rune 常量**，其数值（97）能放进 `byte`。

**底层原理**

- `byte` 是 `uint8` 的别名，`rune` 是 `int32` 的别名 —— 不是
  不同的类型，只是说明数字含义的名字。rune 字面量是无类型常量，所以
  `'a'` 能放进 `byte`，而 `'世'`（19990）放不下，在同一个位置会
  编译失败。

**常见错误**

- 期望 `fmt.Println(b2)` 打印 `a`。它会打印 `97`，因为值*就是*一个
  数字。用 `string(b2)` 或 `%c` 查看字符。

**关键细节：** 单引号构成一个 rune，双引号构成字符串，反引号构成
忽略转义的原始字符串。这是三样不同的东西。

**另见：** strings2（整个字符串中的字节与 rune）·
primitive_types5（类型名）· [本章](../README.md)

**参考资料**

- Go 规范 — Rune 字面量: https://go.dev/ref/spec#Rune_literals
- Go 博客 — 字符串、字节、rune 与字符: https://go.dev/blog/strings
