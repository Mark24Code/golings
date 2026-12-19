# 接口

接口是一组方法签名。任何拥有这些方法的类型都满足它 —— **隐式地**，无需
`implements` 关键字，也没有声明关系。这种反转是 Go 类型系统的标志性特征：
*使用方*声明自己需要什么，而那些在该接口出现之前编写的类型也能满足它。

这四个练习涵盖了接口的全貌：用两个类型满足一个接口、实现标准库的
`Stringer`、从接口值中恢复具体类型，以及通过嵌入组合接口。

## 1. 隐式满足

```go
type Shape interface {
    Area() float64
}

type Rectangle struct{ W, H float64 }
func (r Rectangle) Area() float64 { return r.W * r.H }   // 现在它是一个 Shape

func totalArea(shapes []Shape) float64 { … }
```

`Rectangle` 从未提及 `Shape`。它拥有该方法，因此就满足它 —— 任何包中的任何
类型亦然，包括早于你的接口编写的类型。

由此衍生出两条约定，值得立即采纳：

- **保持接口小巧。** 一到两个方法。`io.Reader` 只有一个方法，却是 Go 中复用
  最多的类型。
- **在使用处定义接口，而非在实现处。** *使用* `Store` 的包声明 `Store` 必须
  做什么；实现它的包只返回自己的具体类型。“接受接口，返回结构体。”

## 2. 接口值是什么

接口值是**两个字**：一个指向类型信息的指针（其中包含方法表），以及一个指向
数据的指针。

```mermaid
flowchart LR
  I["interface value<br/>Shape"] --> T["type descriptor<br/>*Rectangle + 方法表"]
  I --> D["data pointer<br/>the Rectangle"]
  T --> M["Area() → Rectangle.Area"]
```

```ascii
var s Shape = Rectangle{3, 4}

  s: [ type: Rectangle ][ data: ──► {W:3 H:4} ]
          |
          +-- method table: Area -> Rectangle.Area

  var s Shape          -> [ type: nil ][ data: nil ]   s == nil
  var p *Rectangle     -> [ type: *Rectangle ][ nil ]  s != nil  (!)
```

通过接口的调用会在该表中查找 `Area`，并用数据指针调用它 —— 动态分派，
一次间接寻址。

这种布局解释了 Go 中最棘手的那个缺陷：

```go
var p *Rectangle = nil
var s Shape = p
s == nil      // FALSE —— 类型字已设置，只有数据是 nil
```

只有当**两个字**都为 nil 时接口才为 `nil`。将带类型的 nil 指针作为 `error`
返回，会产生 `err != nil` 但里面什么都没有 —— 永远返回字面量 `nil`，不要把
nil 具体指针存入接口变量。

## 3. 取回具体类型

```go
switch x := v.(type) {          // 类型 switch
case int:
    return fmt.Sprintf("int: %d", x)
case string:
    return fmt.Sprintf("string: %s", x)
default:
    return "unknown"
}

n, ok := v.(int)   // 逗号 ok 断言：不匹配时不会 panic
n := v.(int)       // 普通断言：如果 v 不是 int 则 PANICS
```

`interfaces3` 是类型 switch。类型断言在运行时检查类型字；逗号 ok 形式会报告
失败而不是 panic，除了刚刚已经证明类型的代码之外，任何地方都应该使用它。

`any` 是 `interface{}` 的别名 —— 空接口，每个类型都满足它，也是 `fmt.Println`
能接受任何参数的原因。在自己的 API 中使用 `any` 通常意味着你真正想要的是
类型参数（`generics1`）。

## 4. 标准接口与嵌入

实现标准库中的接口可以免费获得相应行为：

```go
func (p Point) String() string { return fmt.Sprintf("(%d, %d)", p.X, p.Y) }
```

这就是 `fmt.Stringer`，现在每个 `%v`、`Print` 和日志行都会按你的方式格式化
`Point`（`interfaces2`）。`error` 是同样的思路，只是方法是 `Error() string`。

接口通过嵌入进行组合：

```go
type Reader interface{ Read() string }
type Writer interface{ Write(s string) }

type ReadWriter interface {   // interfaces4
    Reader
    Writer
}
```

一个类型同时拥有两个方法就满足 `ReadWriter` —— 这正是 `io.ReadWriter`、
`io.ReadCloser` 等接口由 `io.Reader` 和 `io.Writer` 构建的方式。

最后，还有一个值得了解的编译期断言，`interfaces2` 用到了它：

```go
var _ fmt.Stringer = Point{}   // 若 Point 不再满足它，则构建失败
```

它在运行时没有成本，并将未来的重构变成编译错误，而不是意外。

## 常见陷阱

- **接口中的 nil 指针不是 nil 接口。** 经典的 `err != nil` 缺陷。
- **指针接收者方法意味着由 `*T` 满足接口，而非 `T`。** 参见 `methods`
  章节中的表格。
- **普通类型断言会 panic**；除非刚刚检查过，否则使用逗号 ok。
- **大接口难以满足，也难以伪造。** 宁可使用多个小接口。
- **不要为了“测试”而定义只有一个实现的接口** —— 等第二个实现（伪造实现）
  真正出现时，再在使用方定义它。
- **接口分派并非免费**：一次间接调用，而且通常需要在堆上分配以存储值。在
  普通代码中无关紧要，在热循环中则可测量到。

## 练习列表

- **interfaces1** —— 为两个结构体添加 `Area` 方法，并通过 `[]Shape` 求和。
- **interfaces2** —— 实现 `fmt.Stringer`，并带有编译期满足性检查。
- **interfaces3** —— 用类型 switch 恢复具体类型。
- **interfaces4** —— 满足由嵌入两个其他接口构建的接口。

## 来源参考

- [Go 规范：接口类型](https://go.dev/ref/spec#Interface_types) ·
  [类型断言](https://go.dev/ref/spec#Type_assertions) ·
  [类型 switch](https://go.dev/ref/spec#Type_switches)
- [Go FAQ：为什么我的 nil error 值不等于 nil？](https://go.dev/doc/faq#nil_error)
- [Effective Go：接口与方法](https://go.dev/doc/effective_go#interfaces_and_types)
- [Go 代码评审意见：接口](https://go.dev/wiki/CodeReviewComments#interfaces)
- [pkg.go.dev: fmt.Stringer](https://pkg.go.dev/fmt#Stringer) ·
  [io.Reader](https://pkg.go.dev/io#Reader)

**下一章：[enums](../enums/) →** —— 基于定义类型和 `iota` 构建一个小型的
封闭命名值集合。
