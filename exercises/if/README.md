# If

`if` 是 Go 中最朴素的东西，但它仍然值得单独一章——因为它的*形态*正是
大多数 Go 代码的样子。没有三元运算符，没有模式匹配，没有真值性。
取而代之的是一种语句形式，它把变量限制在需要它的分支内，以及一种约定
（提前返回），让正常路径保持平直地沿着函数左侧排列。

这里两个练习都很小：返回两个数中较大的一个，把三个输入映射到三个输出。
有趣的是，一旦认真对待编译器的规则，惯用解法会是什么样子。

## 1. 条件是 `bool`，不是值

```go
if x { … }        // 仅当 x 是 bool 时
if x != 0 { … }   // 对数字要这样写
if s != "" { … }  // 对字符串要这样写
```

没有隐式转换，所以整数、字符串或 nil 指针永远不会是“真值”。这消除了一整类
bug（当你本意是 `if err != nil` 却写了 `if err`），代价是多几个字符。

括号没有了，但花括号是强制的——即使循环体只有一行。再加上 `gofmt`，
这彻底消除了悬空 else 和误导性缩进这两类 bug。

## 2. 语句形式限制变量的作用域

```go
if v, err := strconv.Atoi(s); err == nil {
    use(v)
}
// 这里不存在 v 和 err
```

`if` 可以在条件之前运行一条短语句，用分号分隔。它声明的一切只存在于 `if`
及其 `else` 分支内部。这是真实 Go 中最常见的 `if`——它防止 `err` 泄漏到
函数其余部分，这样下一次调用的 `err` 就不会与这一次混淆。

## 3. 提前返回胜过嵌套

Go 的风格是处理异常情况然后离开，这样主路径永不缩进：

```go
// 惯用写法
func process(s string) (int, error) {
    v, err := strconv.Atoi(s)
    if err != nil {
        return 0, err
    }
    if v < 0 {
        return 0, errors.New("negative")
    }
    return v * 2, nil
}
```

把它与 `if/else` 版本对比，后者的真正工作会随着每个检查不断向右漂移。
`if2` 故意写成那种嵌套形态；直接的修法是 `else if` 链，而值得采用的写法
是一系列各自返回的 `if`。

```ascii
嵌套                          提前返回
------                        ------------
if ok {                       if !ok {
    if ok2 {                      return err
        work()                }
    } else {                  if !ok2 {
        return err                return err
    }                         }
} else {                      work()
    return err
}
```

在一个总是返回的代码块之后写 `else` 是多余的，linter 也会这么说。

## 4. Go 没有什么

- **没有三元运算符。** `max := a > b ? a : b` 不存在；请写 `if`，
  或者对数字使用内置的 `max`/`min`（Go 1.21），这正好一次调用就能完成
  `if1` 的工作。
- **没有真值性**，如上所述。
- **没有 `unless`，没有语句修饰符。** 一种条件形式，多分支时加上 `switch`
  ——下一章会论证，一旦你有三个分支，它就是更好的工具。

## 常见陷阱

- **`if` 内部的 `:=` 会遮蔽**同名的外层变量。对 `err` 来说通常正是你想要的；
  偶尔也是赋值“毫无作用”的原因。
- **在 `if` 语句中声明的变量在 `else` 中也可见**——作用域是整个
  `if/else` 链，而不仅是第一个块。
- **用 `==` 比较浮点数**是一个等待舍入误差的 bug；请与容差
  比较。
- **`if err != nil` 才是检查，而不是 `if err`。** 后者无法编译，
  这正是重点。
- **空分支**（`if cond {} else { … }`）意味着条件需要反过来写。

## 练习列表

- **if1** — 只用 `if` 返回两个数中较大的一个。
- **if2** — 将 "fizz" → "foo"，"fuzz" → "bar"，其他所有 → "baz"，
  看看 `if/else` 链与提前返回相比读起来如何。

## 来源参考

- [Go 语言规范：If 语句](https://go.dev/ref/spec#If_statements)
- [Effective Go：If](https://go.dev/doc/effective_go#if) — 提前返回
  风格，出自官方文档
- [Go 代码审查意见：缩进错误流](https://go.dev/wiki/CodeReviewComments#indent-error-flow)
- [pkg.go.dev：builtin.max](https://pkg.go.dev/builtin#max)（Go 1.21）
- [Go 语言之旅：If](https://go.dev/tour/flowcontrol/5)

**下一章：[switch](../switch/) →** — 三个或更多分支时的同样决策，
以及 Go 版本的 fallthrough 规则。
