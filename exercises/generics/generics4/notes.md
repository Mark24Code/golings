## generics4 — 两个类型参数

```go
func Reduce[A, B any](items []A, init B, f func(B, A) B) B {
    acc := init
    for _, v := range items {
        acc = f(acc, v)
    }
    return acc
}
```

**为什么可行**

- `A` 是元素类型，`B` 是累加器类型，两者**相互独立** —— 因此同一个函数能把
  `[]int` 折叠为 `int`，也能把 `[]string` 折叠为 `string`。折叠本身只是
  对 `f` 的普通循环。

**底层原理**

- 两个参数都从调用中推断：`A` 来自切片，`B` 来自 `init`。这也是累加器类型由
  *初始值*固定的原因 —— `Reduce(nums, 0, …)` 折叠为 `int`，
  `Reduce(nums, 0.0, …)` 折叠为 `float64`。

**常见错误**

- 把 `f` 的参数顺序弄反。签名是 `func(B, A) B` —— 累加器在前、元素在后 ——
  与循环应用它们的顺序一致。参数顺序颠倒的字面量无法编译，这正是类型系统
  物有所值的体现。

**关键细节：**这是实践中大多数泛型代码的形态：以函数为参数的函数。这也是需要
谨慎的形态 —— Go 的建议是先写具体版本，只有在写第三遍时才进行泛化。

**另见：**generics2（约束）· generics3（泛型类型）·
anonymous_functions2（函数类型）· iter1（惰性版本）·
[本章](../README.md)

**参考资料**

- Go 博客 — 何时使用泛型：https://go.dev/blog/when-generics
- Go 规范 — 类型推断：https://go.dev/ref/spec#Type_inference
