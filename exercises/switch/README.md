# switch 语句

`switch` 是多分支条件语句，而 Go 的版本比它看起来的样子（C 语言中的 switch）更有用。
它可以对任何可比较的值进行分支，而不只是整数；它还可以完全省略值，直接对条件进行分支；
每个 case 都可以列出多个值；并且——最重要的一点——**case 不会贯穿到下一个（fall through）**，
所以那个曾困扰过每一位 C 程序员的忘记写 `break` 的问题，在这里根本写不出来。

这三个练习覆盖了两种形式。`switch1` 对变量进行分支，`switch2` 使用无条件的
形式，而 `switch3` 将七个整数映射为七个字符串——正是 `switch` 明显优于
`if/else` 链的场景。

## 1. 表达式 switch：与某个值比较

```go
switch status {
case "open":
    fmt.Println("status is open")
case "closed", "archived":     // 一个 case 中可以列出多个值
    fmt.Println("not accepting writes")
default:
    fmt.Println("unknown status")
}
```

`switch` 后面的值会按从上到下的顺序用 `==` 与每个 case 逐一比较，第一个匹配的
分支会被执行。任何可比较的类型都可以：字符串、数字、布尔值，甚至字段可比较的
结构体和数组。

`switch1` 省略了值，却保留了基于值的 case——`switch { case "open": }`
——这样无法通过编译：没有表达式时，Go 会对 `true` 进行分支，而 `"open"`
不是布尔值。

## 2. 无条件的 switch：可读性很好的 if/else 链

省略表达式，每个 case 都是一个布尔条件：

```go
switch {
case n < 0:
    return "negative"
case n == 0:
    return "zero"
case n < 10:
    return "small"
default:
    return "large"
}
```

这就是 `switch true`，它是长长的 `if/else if` 链的地道替代写法——条件排成一列，
而不是一路向右缩进。`switch2` 中后面什么都没有的 `case:` 是值得遇到一次的
错误：每个 case 都需要有可求值的内容，而兜底分支应该写成 `default`，不是一个
空的 case。

`default` 可以出现在列表中的任何位置，但按惯例放在最后。没有它时，一个没有
匹配任何 case 的 switch 就什么也不做。

## 3. 没有 fallthrough——以及逃生出口

```mermaid
flowchart TB
  S["switch v"] --> C1{"case a"}
  C1 -- 匹配 --> B1["执行分支体"] --> E["结束 — 离开 switch"]
  C1 -- 不匹配 --> C2{"case b"}
  C2 -- 匹配 --> B2["执行分支体"] --> E
  C2 -- 不匹配 --> D["default"] --> E
```

```ascii
switch v
  case a:  匹配 -> 执行分支体 -> 结束
  case b:  匹配 -> 执行分支体 -> 结束
  default:          执行分支体 -> 结束

没有隐式的 fall-through；每个分支体都会退出 switch
```

每个 case 的代码块都会自行结束 switch。因此在 case 中使用 `break` 是多余的
（只有在想要跳出嵌套在 `for` 中的 `switch` 时才需要——而那时你需要的是带标签的
break，因为单独的 `break` 跳出的是 *switch*，而不是循环）。

当你确实想要执行下一个 case 的代码块时，需要明确写出来：

```go
switch n {
case 1:
    fmt.Println("one")
    fallthrough      // 也会执行 case 2 的代码块
case 2:
    fmt.Println("two")
}
```

`fallthrough` 必须是 case 中的最后一条语句，而且它是无条件跳转的——下一个 case
的条件*不会*被求值。它在真实代码中很少见；看到它时应该多留意一下。

## 4. 初始化语句，以及另外两种 switch

和 `if` 一样，switch 可以先执行一条简短语句，将其变量的作用域限定在 switch 内：

```go
switch v := compute(); {      // 无条件的，但 v 在作用域内
case v > 100:
    …
}
```

课程后面还会出现两种相关的形式：

- **类型 switch**——`switch x := v.(type)` 根据接口值内部的动态类型
  选择分支（`interfaces3`）。
- **`select`**——看起来像是针对通道操作的 switch，但它会从
  *就绪* 的 case 中随机选择，而不是按顺序选择（`select1`）。

## 常见陷阱

- **无条件的 switch 是与 `true` 比较**，所以它的 case 必须是布尔表达式。
  混用两种形式正是 `switch1` 的错误。
- **case 按顺序求值**，并在第一个匹配处停止，所以把范围窄的条件放在范围宽的条件之前。
- **在 case 中使用 `break` 没有任何用处**；要跳出外层循环请使用标签。
- **`fallthrough` 会完全跳过下一个 case 的条件。**
- **重复的常量 case 是编译错误**（`case 1: … case 1:`），但无条件 switch 中
  重复的*表达式*不是——第二个只会变得不可达。
- **空的 case 代码块是合法的**，表示“匹配到这里，什么也不做”——有时是有意为之，
  但常常是漏写了一行。

## 练习列表

- **switch1**——对变量进行 switch，而不是省略表达式。
- **switch2**——把空的 `case:` 替换为 `default`。
- **switch3**——将 0–6 映射为星期名称；正是 `switch` 存在的意义。

## 参考资料

- [Go spec: Switch statements](https://go.dev/ref/spec#Switch_statements) ·
  [Fallthrough](https://go.dev/ref/spec#Fallthrough_statements)
- [Effective Go: Switch](https://go.dev/doc/effective_go#switch)
- [A Tour of Go: Switch](https://go.dev/tour/flowcontrol/9) ·
  [Switch with no condition](https://go.dev/tour/flowcontrol/11)
- [Go by Example: Switch](https://gobyexample.com/switch)

**下一章：[functions](../functions/) →**——把这些分支打包成有名字、有参数、
并且可以返回多个值的结构。
