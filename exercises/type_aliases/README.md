# 类型别名与定义类型

两个看起来几乎一样的声明，做的事却完全不同：

```go
type Celsius float64    // 定义类型 — 一个全新的类型
type MyByte  = byte     // 别名 — 现有类型的第二个名字
```

`=` 就是全部区别。定义类型共享其底层表示，但是一个**独立的类型**，编译器不会把它
与其他任何类型混用。别名根本不是类型——它只是一个名字，会被解析掉，并且与它所命名
的类型完全可以互换。

这三个练习让两部分都变得具体：在定义类型之间转换、给它挂载方法，以及看到别名
完全无需转换就能通过。

## 1. 定义类型是独立的

```go
type Celsius float64

var boiling Celsius = 100
func toFahrenheit(c float64) float64 { … }

toFahrenheit(boiling)            // 无法编译
toFahrenheit(float64(boiling))   // 显式转换 — typealias1
```

`Celsius` 和 `float64` 具有相同的布局和相同的算术运算，Go 仍然拒绝互相替代。
这种拒绝正是特性：代码库借此阻止把温度传到期望长度的位置，或把 `UserID` 传到
`OrderID` 该在的位置——这是普通 `int` 参数会招致的那类 bug。

它们之间的转换在运行时是免费的（不生成代码），在源码中是显式的，这正是 Go 想要的
权衡：零成本，意图可见。

注意定义类型*不*继承什么：方法。`type MyTime time.Time` 一开始没有任何方法，
因为新类型的方法集从空开始——只有底层表示会延续过来。

## 2. 方法是你定义类型的原因

```go
type Celsius float64

func (c Celsius) String() string {
    return fmt.Sprintf("%g°C", float64(c))
}

fmt.Sprint(Celsius(25))   // "25°C" — typealias2
```

定义类型提供了挂载行为的地方，而满足 `fmt.Stringer` 会让每次 `fmt` 调用都按你的
方式格式化它。注意里面的 `float64(c)`：直接用 `%v` 格式化 `c` 会再次调用 `String()`，
递归直到栈溢出。先转换到底层类型——这是 Go 中最常见的自己造成的无限循环。

这也是为什么不能给外部类型的别名挂载方法：
`type MyTime = time.Time` 命名的是 `time.Time` 本身，而方法只能声明在当前包中定义的
类型上。

## 3. 别名是同一个类型

```go
type MyByte = byte      // 注意这个 =

var m MyByte = 65
func asByte(b byte) byte { return b }

asByte(m)               // 可以编译：MyByte 就是 byte — typealias3
```

无需转换，没有独立身份，`MyByte` 和 `byte` 在任何地方都可互换，包括方法集和接口
满足。`reflect.TypeOf(m)` 报告的是 `uint8`——那时别名已经消失了。

你已经在使用好几个了：`byte` 本身就是 `uint8` 的别名，`rune` 是 `int32` 的别名，
`any` 是 `interface{}` 的别名。

别名存在的主要目的是：**在不破坏任何人的前提下在包之间移动类型。** 留下
`type OldName = newpkg.NewName`，现有代码在逐步迁移期间就能继续对任一名称编译。
从 Go 1.24 起，别名还可以带类型参数
（`type Set[T comparable] = map[T]struct{}`），这让它们很适合为长泛型类型命名。

除了这些情况，别名通常是错误的工具——它增加了一个名字，却没有增加安全性。

```ascii
type Celsius float64        type MyByte = byte

  Celsius  ─┐ 不同的           MyByte ──┐
  float64  ─┘ 类型             byte   ──┴─► 同一个类型
  需要转换                     无需转换；可互换
  可以携带方法                 不能携带新方法
```

## 4. 在两者之间选择

| 需求 | 使用 |
|---|---|
| 防止混用两个具有相同表示的值 | 定义类型 |
| 挂载方法、满足接口 | 定义类型 |
| 重命名或迁移类型而不破坏调用者 | 别名 |
| 缩短较长的泛型类型名（1.24+） | 别名 |
| 领域概念（`UserID`、`Celsius`、`Weekday`） | 定义类型 |

## 常见陷阱

- **`=` 很容易忽略**，却能改变一切。
- **定义类型一开始没有方法**，即使其底层类型有很多方法。
- **用 `%v` 格式化接收者的 `String()` 会无限递归。** 先转换。
- **不能在其他包类型的别名上声明方法**——那是那个包的类型。
- **无类型常量仍然可以自由转换**：`var c Celsius = 100` 无需转换就能工作，
  所以定义类型无法阻止字面量错误。
- **转换去掉的是含义，而不是成本**：`float64(celsius)` 会丢弃该类型携带的单位。

## 练习列表

- **typealias1**——`Celsius` 不能当作 `float64` 传递；在调用处转换。
- **typealias2**——给 `Celsius` 挂载 `String()`，在内部转换以避免递归。
- **typealias3**——让 `MyByte` 成为真正的别名，使其未经转换就能当作 `byte` 传递。

## 参考资料

- [Go spec: Type definitions](https://go.dev/ref/spec#Type_definitions) ·
  [Alias declarations](https://go.dev/ref/spec#Alias_declarations)
- [Go blog: Alias names](https://go.dev/blog/alias-names) — 包迁移的用例
- [Go 1.24 release notes: generic type aliases](https://go.dev/doc/go1.24#language)
- [pkg.go.dev: fmt.Stringer](https://pkg.go.dev/fmt#Stringer)

**类型与方法层级结束。** 接下来：
[anonymous_functions](../anonymous_functions/) 和 [errors](../errors/)——
携带行为的值，以及 Go 用来代替抛异常的接口。
