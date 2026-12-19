## anonymous_functions3 — 闭包会记住状态

```go
func updateStatus() func() string {
    var index int
    orderStatus := map[int]string{1: "TO DO", 2: "DOING", 3: "DONE"}

    return func() string {
        index++
        return orderStatus[index]
    }
}
```

**为什么可行**

- 返回的字面量引用了外层函数中的 `index` 和 `orderStatus`，所以两者在
  `updateStatus` 返回后都保持存活。每次调用都会推进 `index` 并返回下一个状态。

**深入理解**

- 闭包捕获的是**变量，而不是值**——它持有一个引用。逃逸分析会把 `index` 移到堆上，
  因为它的地址生命周期超过了调用（`go build -gcflags='-m'` 会输出
  `moved to heap: index`）。每次调用 `updateStatus` 都会创建*全新的* `index`，
  所以两次调用产生的两个闭包是独立的；同一个闭包的两个名字共享一个。

**常见错误**

- 在多个 goroutine 之间共享被捕获的变量而不做同步。它是同一个变量，所以并发写入
  是数据竞争——`go test -race` 会标记出来。

**关键细节：** 这个模式就是 Go 实现有状态回调的方式：迭代器、限流器、记忆化器，
以及函数式选项模式（`...func(*Server)`）都是对其配置的闭包。

**另见：** anonymous_functions2 · concurrent1（goroutine 中的闭包） ·
iter1（作为迭代器的闭包） · [本章](../README.md)

**参考资料**

- Go spec — Function literals: https://go.dev/ref/spec#Function_literals
- A Tour of Go — Closures: https://go.dev/tour/moretypes/25
