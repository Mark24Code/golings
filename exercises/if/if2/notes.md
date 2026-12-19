## if2 — 串联条件

```go
func fooIfFizz(fizzish string) string {
    if fizzish == "fizz" {
        return "foo"
    } else if fizzish == "fuzz" {
        return "bar"
    }
    return "baz"
}
```

**为什么可行**

- 每个条件按顺序被检验，第一个匹配的返回。最后的
  `return` 覆盖其他所有情况，这正是“都不是”情况所需要的。

**常见错误**

- 与一个裸值比较——`if fizzish { … }`。Go 没有真值性：条件必须本身是
  `bool`，所以比较是强制的。

**关键细节：** 对一个值有三个或更多分支时是 `switch` 的形态，而
switch 版本读起来更好，因为各个 case 排列成一列：

```go
switch fizzish {
case "fizz":  return "foo"
case "fuzz":  return "bar"
default:      return "baz"
}
```

`if` 也可以先运行一条语句——`if v, err := f(); err == nil` ——它把 `v`
和 `err` 的作用域限制在分支内，是真实 Go 中最常见的 `if`。

**另见：** if1（提前返回）· switch1 / switch3（同样的决策写成 switch）·
[章节](../README.md)

**参考资料**

- Go 语言规范 — If 语句：https://go.dev/ref/spec#If_statements
- Effective Go — If：https://go.dev/doc/effective_go#if
