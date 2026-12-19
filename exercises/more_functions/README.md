# 更多函数

掌握基础之后会经常出现的两项技术：调用自身的函数，以及接受任意数量参数的
函数。两者都是对上一章语法的微小补充，并且在用它们之前各有一个值得了解的
锋利边缘——前者是无界栈，后者是共享的底层数组。

## 1. 递归，以及它在哪里停止

```go
func factorial(n int) int {
    if n <= 1 {
        return 1        // 基本情况 — 唯一的出口
    }
    return n * factorial(n-1)
}
```

基本情况不是细节，它就是整个设计：没有它，调用就永远不会停止回到自身，
程序会以 `runtime: goroutine stack exceeds 1000000000-byte limit` 随后
`fatal error: stack overflow` 终止。

Go 的栈让这件事没有听起来那么危险。一个 goroutine 以 2 KB 的栈开始，
运行时通过分配更大的栈并复制来增长它——所以递归深度受限于一个上限
（64 位默认为 1 GB），而不是某个很小的固定帧数。深递归是可能的；
它只是很少是编写循环最清晰的方式。

Go **不做**的是保证尾调用消除。尾位置的 `return f(n-1)` 仍然消耗一帧，
所以处理百万元素列表的递归函数会使用一百万帧。对于这类情况请写循环；
把递归留给真正递归的结构——树、目录遍历、解析器。

```ascii
factorial(4)
  4 * factorial(3)
        3 * factorial(2)
              2 * factorial(1)
                    1          <- 基本情况，开始回溯展开
              2 * 1  = 2
        3 * 2  = 6
  4 * 6  = 24
```

## 2. 可变参数

```go
func sum(nums ...int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}

sum()             // 0    — nums 是空的（nil）切片
sum(1, 2, 3)      // 6
```

在函数内部，`nums` 就是一个普通的 `[]int`。编译器在调用点根据传入的参数
构建那个切片，所以 `sum()` 接收到一个 `nil` 切片——`len` 为 0，`range`
运行零次，不需要特殊情况。

可变参数必须是**最后一个**，而且只能有一个：

```go
func logf(prefix string, args ...any)   // 可以
func bad(args ...any, suffix string)    // 编译错误
```

这正是 `fmt.Printf(format string, a ...any)` 和 `append(s, vals...)` 的
声明方式——可变函数不是什么奇特的角落，它们就在你写过的第一行 Go 代码里。

## 3. 展开切片：`slice...`

```go
nums := []int{4, 5, 6}
sum(nums...)      // 15 — 将现有切片作为参数传入
sum(nums)         // 编译错误：[]int 不是 int
```

*调用*处的 `...` 后缀表示“这些就是参数”，与声明中的 `...` 相呼应。
没有它，你就是在期望 `int` 的地方传入一个 `[]int`。

有一件事值得了解：展开**不会**复制。函数接收的切片头指向同一个底层数组，
所以写入 `nums[0]` 的可变函数会修改调用者的切片。会保留或修改可变参数的
函数应当先复制它（`slices.Clone`）。

## 常见陷阱

- **没有基本情况，或者参数永远达不到的基本情况**（对奇数输入用 `n-2`）
  就是无限递归——这是栈溢出，而不是挂起。
- **Go 中的递归没有尾调用优化。** 深度会消耗栈帧。
- **`sum(nums)` 与 `sum(nums...)`** ——一个是类型错误，另一个是展开。
  至少这个编译器能抓住。
- **展开的切片是共享的，不是复制的。** 修改可变参数会修改调用者的数据。
- **没有传参数时 `nums` 是 `nil`，不是空的。** 两种情况下 `len(nums) == 0`，
  所以 `range` 是安全的——但 `nums == nil` 为 `true`。
- **可变参数不是可选参数。** `f(a int, b ...int)` 允许调用者省略 `b`，
  但 `b` 中的每个值必须是同一类型。

## 练习列表

- **morefn1** — 递归编写 `factorial`，以 `0! == 1` 为基本情况。
- **morefn2** — 对可变参数 `...int` 求和，然后通过展开切片来调用它。

## 来源参考

- [Go 语言规范：函数类型](https://go.dev/ref/spec#Function_types)（可变
  参数）· [向 ... 参数传递实参](https://go.dev/ref/spec#Passing_arguments_to_..._parameters)
- [pkg.go.dev：fmt.Printf](https://pkg.go.dev/fmt#Printf) — 你每天都在用的
  可变参数签名
- [pkg.go.dev：slices.Clone](https://pkg.go.dev/slices#Clone) — 当可变参数
  必须被保留时
- [Go by Example：递归](https://gobyexample.com/recursion) ·
  [可变函数](https://gobyexample.com/variadic-functions)

**下一章：[strings](../strings/) →** — 这些练习一直在打印的类型，
以及为什么它的长度并非你所想。
