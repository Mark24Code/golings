# 枚举（iota）

Go 没有 `enum` 关键字。它有的是一个已定义的整数类型，加上使用 `iota` 的
`const` 块，这一组合能得到枚举提供的大部分能力：编译器不会与普通 `int`
混淆的独立类型、一组具名值，以及——配合 `String()` 方法——可读的输出。

它**没有**的是穷尽性检查。没有任何东西阻止 `Weekday(42)`，`switch`
漏掉某个分支时也不会有任何警告。了解这层保证的边界在哪里，正是本章的要点。

## 1. 精确理解 `iota`

```go
type Weekday int

const (
    Sunday Weekday = iota   // 0
    Monday                  // 1  — 重复上一行的表达式
    Tuesday                 // 2
    // …
    Saturday                // 6
)
```

`iota` 是 **ConstSpec**（即那一行）在所在 `const` 块中的索引，从 0 开始。
没有 `= …` 的行会重复上一行的表达式，所以 `Monday` 隐含地是
在行索引 1 处求值的 `Weekday = iota`。正是这种重复让 `enums1`
只需在顶部写一个 `= iota` 就能工作。

有两条规则需要记清楚：

- **`iota` 会在每个 `const` 块中重置为 0**，而不是每个文件或每个包。
- **它数的是行，不是常量。** `A, B = iota, iota` 把两者都放在第 0 行。

跳过和移位也由同一条规则自然推出：

```go
const (
    _  = iota             // 用空白标识符跳过 0
    KB = 1 << (10 * iota) // 1 << 10
    MB                    // 1 << 20
    GB                    // 1 << 30
)

const (
    Read Permission = 1 << iota   // 1
    Write                         // 2
    Execute                       // 4  — 位标志集合
)
```

## 2. 为什么具名类型很重要

```go
type Weekday int
func schedule(d Weekday) { … }

schedule(3)          // 可以编译 — 3 是无类型常量
schedule(someInt)    // 无法编译 — int 不是 Weekday
```

声明 `type Weekday int` 会创建一个**独立类型**：普通的 `int` 变量不能传给
期望 `Weekday` 的位置，因此单位混用会在编译期被捕获。无类型常量仍然可以
自由转换，所以字面量 `3` 能通过——这是一个真实的限制，而不是 bug。

这个类型还给你提供了挂载方法的位置，这正是下一步。

## 3. 用 `String()` 输出可读的值

```go
func (c Color) String() string {
    switch c {
    case Red:   return "Red"
    case Green: return "Green"
    case Blue:  return "Blue"
    }
    return fmt.Sprintf("Color(%d)", int(c))
}
```

这满足了 `fmt.Stringer`，因此 `fmt.Println(Red)` 会打印 `Red` 而不是
`0`——这就是 `enums2`。有两个值得照搬的细节：处理**未知**值，而不是返回
`""`；在兜底分支中转换接收者（`int(c)`），因为用 `%d` 格式化 `c` 本身……
当然没问题，但用 `%v` 格式化它会再次调用 `String()`，不断递归直到栈溢出。

只有三个值时手写当然可以。列表一长，就用工具生成：

```sh
go install golang.org/x/tools/cmd/stringer@latest
//go:generate stringer -type=Color
```

## 4. 编译器不会替你做的事

- **没有范围检查。** `Color(99)` 是合法的 `Color`。要在边界处——解析输入时——用
  `switch` 或查找表进行校验。
- **没有穷尽性检查。** 添加 `Yellow` 不会让任何现有的 `switch` 编译失败。
  如果需要，像 `exhaustive` 这样的 linter 可以加上这项检查。
- **零值是第一个常量**，所以你把哪个名字列在第一位，未设置的字段就表示哪个值。
  许多代码库特意把索引 0 留给 `Unknown`，正是为了避免未初始化的值被静默当作有效值。

对于要跨网络或进入数据库的值，优先使用显式的数字而不是按位置排的 `iota`——
重排该块会悄无声息地改变所有已存储的值。

## 常见陷阱

- **`iota` 数的是 ConstSpec 行**，所以空行或注释不会让它前进，但一行写两个名字也只计一次。
- **它在每个 `const` 块中重置。**
- **无论你是否愿意，零值都是有意义的。**
- **用 `%v` 格式化接收者来实现 `String()` 会无限递归。**
- **重排 `iota` 块会重新编号所有值**——一旦这些值被持久化就很危险。
- **值类型上的 `String()` 方法不会妨碍 `*T`**，但这里的指针接收者会导致
  `fmt.Println(Red)` 不使用它。请使用值接收者。

## 练习列表

- **enums1** — 补全星期几的常量块；顶部的一个 `= iota` 会为其余项编号。
- **enums2** — 添加 `String()`，让每种颜色打印出自己的名字。

## 来源参考

- [Go 语言规范：Iota](https://go.dev/ref/spec#Iota) ·
  [常量声明](https://go.dev/ref/spec#Constant_declarations)
- [Effective Go：常量](https://go.dev/doc/effective_go#constants)
- [pkg.go.dev：stringer](https://pkg.go.dev/golang.org/x/tools/cmd/stringer) —
  生成 `String()` 方法
- [Go by Example：枚举](https://gobyexample.com/enums)

**下一章：[type_aliases](../type_aliases/) →** — 为什么 `type Celsius float64` 确实是一个
新类型，以及 `=` 形式又有什么不同。
