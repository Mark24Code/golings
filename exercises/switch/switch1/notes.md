## switch1 — 对值进行 switch

```go
status := "open"
switch status {
case "open":
    fmt.Println("status is open")
case "closed":
    fmt.Println("status is closed")
}
```

**为什么可行**

- 在 `switch` 后面写出值，每个 case 就成了用来与它比较的值。
  有问题的版本省略了 `status`，这会让它变成无条件的 switch——而
  `"open"` 不是布尔值，所以无法通过编译。

**深入理解**

- 无条件的 `switch` 等价于 `switch true`：每个 case 都必须是布尔
  表达式。有表达式时，case 会按源码顺序用 `==` 比较，第一个匹配的胜出——
  所以任何可比较的类型都适用，包括字符串和结构体。

**常见错误**

- 出于 C 语言的习惯在每个 case 末尾加上 `break`。Go 的 case 从不贯穿；
  这个 `break` 什么也不做，而在循环内部它跳出的是 *switch*，而不是循环。

**关键细节：** 一个 case 可以列出多个值——`case "closed", "archived":`——
而没有匹配的 case 且没有 `default` 的 `switch` 就什么也不做。

**另见：** switch2（无条件形式） · switch3（映射值） ·
if2 · [本章](../README.md)

**参考资料**

- Go spec — Expression switches: https://go.dev/ref/spec#Expression_switches
- Go by Example — Switch: https://gobyexample.com/switch
