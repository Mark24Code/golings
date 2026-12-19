# 现代 Go（1.21 – 1.25）

Go 变化很慢，但自 1.21 以来的版本改变了足够多的日常用语，以致五年前凭记忆写的代码
现在读起来已经过时。这一章是一份精选清单：你不再需要写辅助函数的内置函数、两处循环
变化，以及一个消除大家常写错的样板代码的并发辅助函数。

这里的一切都是语言层面的或标准库的——无需 import，无需安装。

## 1. `min`、`max`、`clear`（Go 1.21）

```go
lo := min(3, 1, 2)     // 1  — 两个或更多参数，任意有序类型
hi := max(3, 1, 2)     // 3
clear(m)               // 原地清空映射
clear(s)               // 将切片的每个元素置零（保留其长度）
```

`min` 和 `max` 是**内置函数**，不是某个包里的函数：无需 import，并且适用于任何有序
类型，包括字符串。它们取代了过去每个代码库里都有的手写
`func maxInt(a, b int) int`。

`clear` 有两种行为，区别很重要：对**映射**，它删除每个条目（映射仍可用，`len`
变为 0）；对**切片**，它把每个元素设为零值，而**长度不变**。要清空切片，你仍然
要写 `s = s[:0]`。

## 2. 对整数 range（Go 1.22）

```go
for i := range 5 { … }     // i = 0,1,2,3,4
for range 3 { … }          // 重复三次
```

`modern2`。三子句的 `for i := 0; i < n; i++` 仍然存在，并且在需要步长或不同起点
时仍然是正确的，但纯计数循环——最常见的一种——不再需要它了。对负数或零值 range 会
运行零次。

## 3. 每次迭代独立的循环变量（Go 1.22）

这是影响面最大的变化。在 1.22 之前，循环声明**一个**变量，每次迭代重复使用它：

```ascii
pre-1.22                        1.22 and later

  item ──┬── closure 1            item#1 ── closure 1
         ├── closure 2            item#2 ── closure 2
         └── closure 3            item#3 ── closure 3
  one variable, everyone          each iteration declares its own
  sees the last value
```

所以在循环中创建的闭包和 goroutine 都捕获同一个变量，通常看到的是最后一个值——这是
被报告最多的 Go bug，过去要在循环体顶部写 `item := item` 来绕过。自 1.22 起，每次
迭代都会声明一个新变量，普通的闭包就是正确的。

`modern5` 深入探讨的微妙之处：这只适用于**循环声明**的变量。把变量提升到循环外面
并用 `=` 赋值，你就回到了旧的共享变量行为——一个变量，每个闭包都看到最后一个值。
修复办法是让循环用 `:=` 声明它。

## 4. 对函数 range（Go 1.23）

```go
func countUp(n int) iter.Seq[int] {
    return func(yield func(int) bool) {
        for i := 1; i <= n; i++ {
            if !yield(i) {     // 消费者跳出了——停止生产
                return
            }
        }
    }
}

for v := range countUp(3) { … }     // 1, 2, 3
```

`modern3`。任何形状为 `func(yield func(V) bool)` 的函数都可以被直接 range。当消费
者停止时（`break`、`return`、错误路径），`yield` 返回 `false`，而忽略该返回值的
迭代器会继续向一个已经离开的循环生产。`iterators` 章节完整介绍了该协议。

## 5. `WaitGroup.Go`（Go 1.25）

```go
var wg sync.WaitGroup
for _, n := range nums {
    wg.Go(func() {          // Add(1)、go 和 defer Done() — 一次调用完成
        total.Add(int64(n))
    })
}
wg.Wait()
```

`modern4`。经典的三行舞步——`wg.Add(1)`、`go func(){`、`defer wg.Done()`——有两个
它会消除的失败模式：完全忘记 `Add`（于是 `Wait` 立即返回，你去读取尚不存在的结果，
这正是练习中的 bug），以及在 goroutine *内部*调用 `Add`，这会与 `Wait` 产生竞争。

## 同样值得了解

- **`for i, v := range slices.All(s)`** 及类似函数（1.23）— 集合辅助函数的迭代器
  版本。
- **`errors.Join`**（1.20）— 把多个失败合并为一个错误（`errors5`）。
- **`sync.OnceValue` / `OnceFunc`**（1.21）— 返回值的惰性初始化。
- **`slices` 和 `maps`**（1.21）— `Sort`、`Contains`、`Clone`、`Keys`、`Values`；
  大家以前手写的泛型辅助函数。
- **`testing/synctest`**（GA 1.25）— 测试中的确定性时间（`synctest1`）。
- **JSON 标签中的 `omitzero`**（1.24）— 真正表示“零值”的 `omitempty`（`stdlib7`）。

## 常见陷阱

- **`clear(slice)` 不会缩短切片。** 用 `s = s[:0]` 清空切片。
- **`min`/`max` 至少需要两个参数**，并且都属于同一种有序类型。
- **1.22 的循环修复只适用于循环声明的变量** — 这正是 `modern5` 的全部意义。
- **忽略 `yield` 的 `false` 的迭代器**会在消费者离开后继续运行。
- **`wg.Go` 仍然需要 `wg.Wait()`**；它取代的是 `Add`/`Done`，而不是等待。
- **语言变化由 `go.mod` 中的 `go` 行控制。** 声明 `go 1.21` 的模块即使在新工具链
  上也不会获得 1.22 的循环语义。

## 练习列表

- **modern1** — 用内置的 `min`、`max`、`clear` 替换手写辅助函数。
- **modern2** — 对整数 range，而不是三子句循环。
- **modern3** — 实现一个 `iter.Seq[int]` 函数体，尊重 `yield` 的结果。
- **modern4** — 用 `wg.Go` 启动受跟踪的 goroutine。
- **modern5** — 让循环声明变量，使每个闭包捕获自己的变量。

## 来源参考

- [Go 1.21 发布说明](https://go.dev/doc/go1.21#language) ·
  [1.22](https://go.dev/doc/go1.22#language) ·
  [1.23](https://go.dev/doc/go1.23#language) ·
  [1.24](https://go.dev/doc/go1.24) · [1.25](https://go.dev/doc/go1.25)
- [Go 博客：在 Go 1.22 中修复 for 循环](https://go.dev/blog/loopvar-preview)
- [Go 博客：基于函数类型的 range](https://go.dev/blog/range-functions)
- [pkg.go.dev：builtin](https://pkg.go.dev/builtin) ·
  [sync.WaitGroup.Go](https://pkg.go.dev/sync#WaitGroup.Go)

**下一章：[iterators](../iterators/) →** — 完整介绍 `modern3` 中的 `iter.Seq`
协议，包括如何暂停一个迭代器。
