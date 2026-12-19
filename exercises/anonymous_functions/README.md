# 匿名函数与闭包

函数字面量是没有名字的函数，就地写在需要它的地方。它像其他函数一样有类型
（`func(string)`），因此可以立即调用、存入变量、作为参数传递或作为结果返回。

让它不只是语法糖的，是当它引用外层作用域中的变量时发生的事情：该字面量变成了
**闭包**，而那个变量的生命周期会超过声明它的函数。这一机制支撑着
`defer`、回调、中间件、迭代器，以及 Go 中每一种“给我一个能记住某些东西的函数”的
模式。

## 1. 字面量，以及立即调用

```go
func(name string) {
    fmt.Printf("Hello %s", name)
}("Gopher")        // 末尾的 (...) 调用它
```

末尾的括号就是调用。如果没有与参数匹配的参数列表，就没有东西可以调用——
这就是 `anonymous_functions1`。这种立即调用的形式在 Go 中很少见；常见的形式是
把字面量赋给变量、传递它，或者 `go func(){…}()`。

赋值给变量意味着变量的类型就是那个**签名**：

```go
var sayBye func(name string)      // 函数类型的变量
sayBye = func(name string) {      // 字面量必须完全匹配
    fmt.Printf("Bye %s", name)
}
```

`anonymous_functions2` 是不匹配——把 `func()` 赋给了 `func(string)` 变量，
而且函数体引用了一个从未声明的参数。函数类型是结构性的：按顺序比较参数类型和结果
类型。参数名不参与。

## 2. 闭包捕获变量，而不是值

```go
func updateStatus() func() string {
    var index int                        // 在 updateStatus 返回后仍然存在
    orderStatus := map[int]string{1: "TO DO", 2: "DOING", 3: "DONE"}

    return func() string {
        index++
        return orderStatus[index]
    }
}

next := updateStatus()
next()   // "TO DO"
next()   // "DOING"
```

`index` 声明在 `updateStatus` 中并被返回的字面量引用，所以它不能在 `updateStatus`
返回时消失。编译器的逃逸分析把它移到堆上，闭包持有一个引用——**而不是副本**。
每次调用 `updateStatus` 都会产生一个全新的 `index`；两次调用产生的两个闭包是独立的，
而*同一次*调用产生的两个闭包共享一个。

```ascii
next := updateStatus()        other := updateStatus()

  next ──► closure ──► index(1)   other ──► closure ──► index(2)
                        ▲                                 ▲
        每次调用 updateStatus 都会创建一个新变量

  a := updateStatus()
  b := a                       两个名字，一个闭包，一个 index
```

这种共享既是全部意义所在（一个不断前进的计数器），也是全部危险所在
（两个 goroutine 修改同一个被捕获的变量会造成数据竞争——需要加保护，
就像 `concurrent1` 那样）。

## 3. 闭包实际出现在哪里

```go
defer func() { … }()                       // defer，每次都是
go func() { … }()                          // goroutine
sort.Slice(xs, func(i, j int) bool { … })  // 回调
http.HandleFunc("/", func(w, r) { … })     // 处理器
func(next http.Handler) http.Handler { … } // 中间件
func(yield func(int) bool) { … }           // range-over-func 迭代器（1.23）
```

有两个惯用法值得命名：

- **函数式选项**——构造函数接受 `...func(*Server)`，每个选项都是对它将设置的值的
  闭包。这就是 Go 实现可选参数的方式。
- **通过函数进行依赖注入**——传入 `func(context.Context) (T, error)` 而不是一个
  只有一个方法的接口。可替换性相同，仪式更少（`di1`）。

## 4. 循环变量的变化

在 **Go 1.22** 之前，循环的所有迭代共享同一个变量，所以在循环内部创建的闭包都
捕获同一个：

```go
for _, v := range items {
    go func() { use(v) }()   // 1.22 之前：每个 goroutine 看到的都是最后的 v
}
```

过去的修复方式是在函数体顶部写 `v := v`。从 1.22 起，每次迭代都会声明一个新的
变量，所以普通的闭包会捕获你期望的内容。本仓库使用 Go 1.26——直接正常写，
并在阅读旧代码时认识旧的 `v := v` 这一行是干什么用的。

## 常见陷阱

- **闭包按引用捕获。** 在闭包创建之后修改被捕获的变量，会改变闭包看到的内容。
- **被捕获的变量会逃逸到堆上**，所以闭包不是免费的——通常无关紧要，
  偶尔会在热路径中显现出来（`go build -gcflags='-m'`）。
- **同一次调用产生的两个闭包共享状态**；两次调用产生的则不共享。
- **递归字面量需要先声明一个变量**：`var f func(int) int`
  然后 `f = func(n int) int { … f(n-1) … }`。
- **函数类型必须完全匹配**——按顺序的参数类型和结果类型。
- **`defer func(){…}()` 在返回时运行；`defer f()` 现在就会求值 `f` 的参数。**
  见 `defer` 章节。

## 练习列表

- **anonymous_functions1**——内联字面量需要传入参数才能被调用。
- **anonymous_functions2**——让字面量与声明的函数类型匹配，并使用它的参数。
- **anonymous_functions3**——返回一个在多次调用之间保持 `index` 存活的闭包。

## 参考资料

- [Go spec: Function literals](https://go.dev/ref/spec#Function_literals) ·
  [Function types](https://go.dev/ref/spec#Function_types)
- [Go blog: Fixing for loops in Go 1.22](https://go.dev/blog/loopvar-preview)
- [Effective Go: Function literals](https://go.dev/doc/effective_go#func_literals)
- [Go by Example: Closures](https://gobyexample.com/closures)

**下一章：[defer](../defer/) →**——Go 在退出时替你运行的闭包。
