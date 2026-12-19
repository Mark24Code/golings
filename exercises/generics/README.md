# 泛型

在 Go 1.18 之前，编写一个同时适用于 `[]int` 和 `[]string` 的函数，要么按类型
复制粘贴，要么把所有内容都经由 `interface{}` 传递并在入口处放弃类型检查。
泛型消除了这种取舍：函数或类型可以接受**类型参数**，编译器对照**约束**检查
每一次使用，代码保持与手写代码同等的静态类型。

这四个练习构建了完整的词汇 —— 类型参数、允许多种类型的约束、泛型数据结构，
以及接受函数作为参数的泛型函数。

## 1. 类型参数

```go
func Print[T any](value T) {
    fmt.Println(value)
}

Print("Hello")   // T 推断为 string
Print(42)        // T 推断为 int
Print[float64](3)  // 显式指定，很少需要
```

名称后面的方括号声明参数；每个参数都需要约束，`any` 表示“没有限制”。
`generics1` 是一个缺少参数类型的函数 —— 泛型之前的答案会是
`value interface{}`，它打印效果相同，却什么也没告诉编译器。

类型推断意味着调用处几乎从不需要写方括号。推断基于*实参*进行，因此仅出现在
返回类型中的类型参数必须显式提供。

## 2. 约束就是接口

约束是用作类型集而非方法集的接口：

```go
type Number interface {
    ~int | ~int64 | ~float64      // 类型项的联合
}

func addNumbers[T Number](a, b T) T {
    return a + b       // 合法：集合中的每个类型都支持 +
}
```

这就是 `generics2`。约束使函数体可被检查 —— 允许 `+` 是因为它对集合中的每个
类型都有效。把集合放宽到 `any`，同一个函数体就不再能编译。

`~` 很重要：`~int` 表示“**底层类型**为 `int` 的任何类型”，因此像
`type Celsius float64` 这样的定义类型满足 `~float64`。没有波浪号时只有完全
相同的类型符合条件，你代码库中的所有领域类型都会被排除。

语言或标准库自带三种约束：

| 约束 | 允许 | 支持的操作 |
|---|---|---|
| `any` | 所有类型 | 赋值、传递 |
| `comparable` | 支持 `==` 的类型 | 映射键、相等比较 |
| [`cmp.Ordered`](https://pkg.go.dev/cmp#Ordered) | 数字和字符串 | `<`、`>`、排序、`min`/`max` |

`cmp.Ordered`（Go 1.21）在大多数场景下取代了较早的
`golang.org/x/exp/constraints.Ordered`。

## 3. 泛型类型

```go
type Stack[T any] struct {
    items []T
}

func (s *Stack[T]) Push(x T)      { s.items = append(s.items, x) }
func (s *Stack[T]) Pop() (T, bool) {
    if len(s.items) == 0 {
        var zero T          // 泛型中表示“空值”的唯一方式
        return zero, false
    }
    top := s.items[len(s.items)-1]
    s.items = s.items[:len(s.items)-1]
    return top, true
}
```

`generics3`。有两个细节容易让人踩坑：**接收者要重复类型参数**
（`*Stack[T]`，而不是 `*Stack`），并且**方法不能引入新的类型参数** —— 只能
使用类型自身的参数。需要自己参数的方法必须写成普通函数。

`var zero T` 是泛型的零值。不能为未知的 `T` 写 `nil` 或 `0`，因此返回
`(T, bool)` 是逗号 ok 惯用法的泛型写法。

## 4. 多个参数，以及函数作为参数

```go
func Reduce[A, B any](items []A, init B, f func(B, A) B) B {
    acc := init
    for _, v := range items {
        acc = f(acc, v)
    }
    return acc
}

Reduce([]int{1,2,3,4}, 0, func(acc, n int) int { return acc + n })      // 10
Reduce([]string{"a","b"}, "", func(acc, s string) string { return acc+s }) // "ab"
```

`generics4`。两个独立的参数 —— 元素类型和累加器类型 —— 让同一个函数能把
`[]int` 折叠为 `int`，把 `[]string` 折叠为 `string`。类型推断会从实参中把
两者都填好。

## 5. 何时*不要*使用泛型

Go 团队自己的指导是先写具体版本。泛型真正发挥价值的情况是：

- 你在编写一个**容器**（`Stack[T]`、`Set[T]`、缓存），
- 你在编写一个**适用于切片、映射或通道的通用算法** ——
  这正是 `slices` 和 `maps` 包现在的样子，
- 或者你本来就打算把同一个函数写三遍。

当各类型需要真正不同的行为时，泛型**没有**帮助 —— 那是接口的用途 —— 而且泛型
签名总是比具体签名更难读。该用类型参数的地方在签名中写成 `any` 是一种
代码坏味道；该用普通 `[]string` 的地方却用类型参数则是相反的坏味道。

## 常见陷阱

- **方法不能有自己的类型参数。** 写成普通函数。
- **接收者必须重复参数**：`func (s *Stack[T]) …`。
- **在联合中忘记 `~`** 会排除基于这些底层类型的所有定义类型。
- **`comparable` 不是 `cmp.Ordered`** —— 它提供 `==`，而不是 `<`。
- **类型推断只基于实参**；仅出现在结果中的参数必须显式给出。
- **`var zero T`** 是你生成无法命名的零值的方式。
- **泛型代码按类型形状编译（GC shape stenciling）**，因此泛型函数并非没有
  成本 —— 但成本在于编译时间和代码体积，而不是每次调用的装箱。

## 练习列表

- **generics1** —— 为函数添加类型参数，使其能接受字符串和整数。
- **generics2** —— 把约束放宽为数值类型的联合，并为函数加上参数类型和返回类型。
- **generics3** —— 在泛型 `Stack[T]` 上实现 `Push`/`Pop`，包括泛型零值。
- **generics4** —— 用两个类型参数把任意切片折叠为任意累加器。

## 来源参考

- [Go 博客：泛型简介](https://go.dev/blog/intro-generics) ·
  [何时使用泛型](https://go.dev/blog/when-generics)
- [Go 语言规范：类型参数](https://go.dev/ref/spec#Type_parameter_declarations) ·
  [类型约束](https://go.dev/ref/spec#General_interfaces)
- [pkg.go.dev: cmp.Ordered](https://pkg.go.dev/cmp#Ordered) ·
  [slices](https://pkg.go.dev/slices) · [maps](https://pkg.go.dev/maps)
- [Go 之旅：泛型](https://go.dev/tour/generics/1)

**下一章：[modern](../modern/) →** —— 与泛型一同到来、改变了日常 Go 写法的
内置功能和循环语义。
