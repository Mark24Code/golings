# Defer

`defer` 安排一次调用在周围的**函数**返回时运行——不是代码块结束时，
也不是之后的某个时刻。它会在每条退出路径上运行：正常返回、提前返回、
`t.Fatal`，甚至 panic 向上展开调用栈时。

正是最后这个性质让它成为 Go 中的清理机制。Go 中没有 `finally`、
没有 RAII、没有析构函数；有的是 `defer`，就放在它所清理的东西下面
一行，让读者能一起看到这一对。

## 1. 后进先出，以及参数何时求值

```go
func order() (seq []int) {
    defer func() { seq = append(seq, 1) }()
    defer func() { seq = append(seq, 2) }()
    defer func() { seq = append(seq, 3) }()
    return   // 依次运行 3，然后 2，然后 1  →  [3 2 1]
}
```

被推迟的调用被压入栈中，按**后进先出**运行——这就是 `defer1`。
LIFO 是清理的正确顺序：最后获取的资源最先释放，因此在一个打开
文件内部获取的锁会在文件关闭之前释放。

规则的另一半每个人都会踩一次：

```go
i := 0
defer fmt.Println(i)   // 打印 0 —— i 此时已经求值
i = 42
```

**参数在 `defer` 语句执行时求值；调用发生得更晚。** 如果你想要返回值
时的值，就把工作包进字面量——`defer func(){ fmt.Println(i) }()`。

## 2. 保证清理

```go
func process(r *Resource, early bool) {
    defer r.Close()   // 放在函数开头，紧接获取之后

    if early {
        return        // Close 仍会运行
    }
    // … 更多工作，更多 return …
}
```

`defer2` 就是这种形态，而且这也是大多数真实 Go 代码的形态：

```go
f, err := os.Open(name)
if err != nil {
    return err
}
defer f.Close()

mu.Lock()
defer mu.Unlock()

resp, err := http.Get(url)
if err != nil {
    return err
}
defer resp.Body.Close()
```

模式总是：获取，检查错误，在下一行 `defer` 释放。在错误检查**之前**
defer 就是 bug——你会在一个 `nil` 文件上调用 `Close`。

## 3. 命名返回值：`defer` 可以改变返回的结果

在带有命名返回值的函数中，`return x` 会把 `x` 赋给结果变量，*然后*
运行 defer，所以被推迟的闭包仍然可以修改它：

```ascii
return x
   │
   ├─ 1. 把 x 赋给命名返回值
   ├─ 2. 运行被推迟的调用（它们仍可修改它）
   └─ 3. 真正返回
```

```go
func safeRun(fn func()) (err error) {
    defer func() {
        if r := recover(); r != nil {
            err = fmt.Errorf("recovered: %v", r)   // 设置的是结果
        }
    }()
    fn()
    return nil
}
```

这只对**命名**返回值有效——匿名的 `(error)` 让闭包无处可赋值。这就是
`errors4` 中 recover 模式背后的机制，也是
`defer func(){ err = errors.Join(err, f.Close()) }()` 背后的机制，
后者可以防止失败的 `Close` 被静默丢弃。

## 4. 它的成本，以及它不会运行的地方

从 Go 1.14 起，大多数 defer 是**开放编码**的——编译器会把它们内联到
每条返回路径上，所以在直线代码函数中的一个 `defer` 只花费几纳秒。
位于循环中，或处在编译器无法解析的条件下的 defer，则会退回到堆分配的
defer 记录，成本更高。

有两种情况下被推迟的调用永远不会发生：

- **`os.Exit`** 会立即终止。被信号杀死的进程也是如此。
- **永不返回的 goroutine**——defer 依附于函数调用，所以被阻塞的
  goroutine 的清理也永远不会运行。

还有一个时间点容易让人意外：**循环中的 `defer`** 会一直堆积到
*函数*返回，而不是每次迭代结束。在循环中用 `defer f.Close()` 打开
一千个文件，就会持有一千个文件描述符。把循环体放进单独的函数（或每次
迭代调用的闭包）中，这样 defer 每次都会触发。

## 常见陷阱

- **参数立即求值**；只有调用被延迟。
- **循环中的 `defer` 会累积**——一个函数，一个 defer 栈。
- **在检查错误之前 defer** 会在 nil 值上推迟一次调用。
- **在 `Lock()` 之后立即 `defer mu.Unlock()`** 是惯用法；其他做法都容易
  导致解锁永远不会发生。
- **写入者上被推迟的 `Close` 会吞掉其错误。** 如果写入必须持久化，
  就把它赋给命名返回值。
- **只有命名返回值**才能被被推迟的闭包修改。
- **`recover()` 只有在被 defer 的函数直接调用时才有效**——不能再嵌套
  深一层。

## 练习列表

- **defer1** —— 三个被推迟的 append 按相反顺序运行，塑造命名返回值。
- **defer2** —— 在开头 defer 清理，这样提前返回的路径也会运行它。

## 来源参考

- [Go 规范：defer 语句](https://go.dev/ref/spec#Defer_statements) ·
  [return 语句](https://go.dev/ref/spec#Return_statements) ——
  先赋值再运行 defer 的顺序
- [Effective Go：Defer](https://go.dev/doc/effective_go#defer)
- [Go 博客：Defer、Panic 和 Recover](https://go.dev/blog/defer-panic-and-recover)
- [Go 1.14 发行说明](https://go.dev/doc/go1.14#runtime) —— 开放编码的 defer

**下一章：[errors](../errors/) →** —— 这些清理所保护的值，以及把它们
向上传递的链条。
