# 方法

方法就是带**接收者**的函数——一个写在名称之前的额外参数，把函数绑定到
一个类型上。语法就这么点，却带来了三样东西：点号调用记法、接口满足，
以及一个紧挨着所操作数据的自然的行为归属。

唯一重要的决定是接收者的形式。`(r T)` 接收一份副本；`(r *T)` 接收一个
地址。这个选择不仅仅关乎修改——它还决定哪些值能满足接口，这正是让人
意外的地方。

## 1. 值接收者 vs 指针接收者

```go
func (r Rectangle) Area() float64 {         // 副本：只读
    return r.Width * r.Height
}

func (r *Rectangle) Scale(factor float64) { // 地址：原地修改
    r.Width *= factor
    r.Height *= factor
}
```

`methods1` 在同一个类型上实现了两者。`Area` 即使想也无法改变调用方的
矩形——它持有的是副本。`Scale` 可以，因为它持有地址。

当方法**修改**接收者、当结构体**足够大**以致复制有成本、或者当它持有
不能复制的东西（`sync.Mutex`、`strings.Builder`）时，选择指针接收者。
对于小型不可变值——坐标、时长、枚举——选择值接收者。

然后要**一致地**应用它：如果一个类型的任何方法需要指针接收者，就给它
所有方法都用指针接收者。混合接收者会让下面关于方法集的规则在远处
伤人。

## 2. 方法集——意外背后的规则

直接调用方法时，Go 会替你插入 `&` 和 `*`，所以在可寻址变量上两者
都能用：

```go
r := Rectangle{3, 4}
r.Area()      // 值接收者作用于值
r.Scale(2)    // 指针接收者：编译器改写为 (&r).Scale(2)
```

接口则没有这种帮助。满足接口的是**方法集**：

| 接收者 | 在 `T` 的方法集中 | 在 `*T` 的方法集中 |
|---|---|---|
| `func (t T)` | 是 | 是 |
| `func (t *T)` | **否** | 是 |

```go
type Scaler interface{ Scale(float64) }

var s Scaler = Rectangle{3, 4}    // 无法编译
var s Scaler = &Rectangle{3, 4}   // 没问题
```

错误信息是*"Rectangle does not implement Scaler (method Scale has pointer
receiver)"*——这是一条值得瞬间认出的消息。原因是可寻址性：接口持有值的
副本，而接口内部的副本没有地址可寻，所以指针接收者方法没有东西可以
修改。

同一条规则也解释了为什么 `r.Scale(2)` 在无法取地址的值上会失败，比如
映射条目（`m["k"].Scale(2)`）或函数的返回值。

## 3. 任意命名类型上的方法

```go
type Celsius float64

func (c Celsius) Fahrenheit() float64 {
    return float64(c)*9/5 + 32
}

Celsius(100).Fahrenheit()   // 212
```

接收者不局限于结构体——任何**在你包中定义的**类型都可以有方法，包括
底层类型是数字、字符串、切片或函数类型。`methods2` 是温度的例子；
在命名切片类型上实现 `sort.Interface`（`applied1`）以及
`http.HandlerFunc`（函数类型上的方法）都是同样的技巧在起作用。

注意里面的转换：`float64(c)` 是必需的，因为 `Celsius` 是与 `float64`
*不同*的类型。这种区别属于 `type_aliases` 章节。

两个限制：你不能为其他包的类型定义方法（`func (t time.Time) Foo()`
会被拒绝），也不能为指针类型或接口类型定义方法。需要附加行为时，
把外部类型包装进你自己的已定义类型。

## 4. 方法是函数，可以作为值使用

```go
f := r.Area          // 方法值：r 此时被捕获
f()                  // 12

g := Rectangle.Area  // 方法表达式：接收者变成第一个参数
g(r)                 // 12
```

方法值在创建的那一刻绑定接收者——当接收者随后被修改时，这就是"为什么
它用了旧值？"的常见来源。方法表达式把方法变成普通函数，正是方法可以
被传递到期望 `func(T) U` 的地方的方式。

## 常见陷阱

- **指针接收者方法不在 `T` 的方法集中**，所以 `T` 不满足这些方法所
  提供的接口。请传 `&t`。
- **同一个类型上混用接收者**会让读者难以预料上述行为。选定一种。
- **值接收者每次调用都会复制。** 在热循环中的大结构体，这是真实的开销。
- **在 `nil` 指针上的方法是合法的**，只有当函数体解引用时才会 panic——
  处理 `nil` 的 `*Node` 树方法是惯用做法。
- **不能为其他包的类型添加方法**；请围绕它定义你自己的类型。
- **用 `%v` 格式化接收者的 `String()` 方法会无限递归**并爆栈。先转换：
  `float64(c)`。

## 练习列表

- **methods1** —— 在同一个结构体上实现 `Area`（值接收者，读取）和
  `Scale`（指针接收者，修改）。
- **methods2** —— 在命名的非结构体类型上附加方法，转换接收者来做算术。

## 来源参考

- [Go 规范：方法声明](https://go.dev/ref/spec#Method_declarations) ·
  [方法集](https://go.dev/ref/spec#Method_sets) ·
  [方法值](https://go.dev/ref/spec#Method_values)
- [Effective Go：指针 vs. 值](https://go.dev/doc/effective_go#pointers_vs_values)
- [Go 代码评审意见：接收者类型](https://go.dev/wiki/CodeReviewComments#receiver-type)
- [Go 之旅：方法](https://go.dev/tour/methods/1)

**下一章：[interfaces](../interfaces/) →** —— 这些方法集是针对什么
检查的，以及 Go 如何在无需声明的情况下实现多态。
