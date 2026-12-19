## switch2 — 无条件的 switch 需要 `default`

```go
switch {
case 0 > 1:
    fmt.Println("zero is greater than one")
default:
    fmt.Println("one is greater than zero")
}
```

**为什么可行**

- `switch` 后面没有表达式时，每个 case 都是布尔条件。后面什么都没有的
  `case:` 没有可求值的内容；兜底分支应该写成 `default`。

**深入理解**

- 无条件形式是 `switch true` 的简写，所以每个 case 会按顺序与 `true`
  比较。这使它成为 `if / else if` 链的直接替代写法——条件排成一列，
  而不是一次缩进一级地向右漂移。

**常见错误**

- 认为 `default` 必须放在最后。它可以出现在 case 列表的任何位置，
  并且仍然只在其他 case 都没有匹配时才执行——不过按惯例放在最后。

**关键细节：** switch 也可以先执行一条语句——
`switch v := compute(); { case v > 100: … }`——将 `v` 的作用域限定在 switch 内。

**另见：** switch1（表达式形式） · if2（它所替代的链） ·
select1（一种随机选择的 switch 形状语句） ·
[本章](../README.md)

**参考资料**

- Go spec — Expression switches: https://go.dev/ref/spec#Expression_switches
- Effective Go — Switch: https://go.dev/doc/effective_go#switch
