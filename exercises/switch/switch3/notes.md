## switch3 — 将值映射为结果

```go
func weekDay(day int) string {
    switch day {
    case 0:
        return "Sunday"
    case 1:
        return "Monday"
    // ...
    default:
        return ""
    }
}
```

**为什么可行**

- 一个值，七种结果：每个 case 用 `==` 比较 `day` 并返回。这与七个 `if`
  的逻辑相同，但分支结构一目了然。

**常见错误**

- 在一个必须返回值的函数中漏掉 `default`。每条路径都需要一个 `return`，
  而“switch 覆盖了 0–6”不是编译器能够验证的事情——它会以缺少返回语句
  为由拒绝该函数。

**关键细节：** 对于这种密集的整数到字符串映射，带范围检查的包级
切片（`var days = [...]string{"Sunday", …}`）通常更清晰也更快。
当 case 不规律时用 `switch`，当它们是索引时用表。

**另见：** switch1 · enums2（`iota` 加上 `String()` 方法——这种映射的
类型化版本） · if2 · [本章](../README.md)

**参考资料**

- Go spec — Expression switches: https://go.dev/ref/spec#Expression_switches
- Go by Example — Switch: https://gobyexample.com/switch
