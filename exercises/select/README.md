# Select

单独一个通道操作会让你只对一条通道做出承诺：`<-ch` 只等待 `ch`，
别无其他。`select` 解除了这个承诺。它列出多个通道操作，阻塞直到
其中**一个**可以继续，运行该分支，并放弃其余。

这一个原语涵盖了真实并发代码所需的大部分内容：取最先到达的答案，
在截止时间后放弃，非阻塞地轮询，以及在有人取消时停止。这里的三个
练习就是这些形态；`context` 和 `concurrency_patterns` 则是它们的组合。

## 1. `select` 如何选择

编译器把 `select` 编译成对 `runtime.selectgo` 的调用，后者做两遍：

1. **轮询。** 它以*随机排列*的顺序遍历各分支，并取当前可以继续的
   第一个。
2. **停靠。** 如果没有分支可以继续，它把 goroutine 同时加入每条通道的
   等待队列并停靠。第一条就绪的通道会唤醒它，运行时再将其从其他
   队列中移除。

两个值得记住的后果：

- **就绪的分支按均匀随机选择，绝不是从上到下。** 分支顺序不携带
  优先级。如果需要优先级，就嵌套：先在带 `default` 的 `select` 中
  尝试紧急通道，然后再回退到完整的 `select`。
- **停靠的 `select` 在等待时不花费任何东西。** 它不是轮询循环；
  在发送者或计时器唤醒它之前，goroutine 不在运行队列中。

```mermaid
flowchart LR
  A(["chan a"]) --> S{"select"}
  B(["chan b"]) --> S
  T(["time.After(d)"]) --> S
  S --> W["最先就绪者胜出<br/>(多个就绪时随机选择)"]
```

```ascii
chan a         -+
chan b         -+-> select -> 最先就绪者胜出
time.After(d)  -+             （多个就绪时随机选择）
```

## 2. 超时：让工作与时钟赛跑

```go
select {
case v := <-ch:
    return v, true
case <-time.After(d):
    return 0, false
}
```

`time.After(d)` 返回一个通道，它在 `d` 之后收到一个值。把它放在
`select` 中与真正的工作并排，意味着：先发生者胜出，而落败者只是
永远不会被选中。

一个旧的注意事项已经过期。在 Go 1.23 之前，`time.After` 创建的计时器
会保留到触发为止，所以热循环中的超时会堆积计时器 —— 这就是风格指南
建议使用 `time.NewTimer` 并调用 `Stop` 的原因。从 Go 1.23 起，只要计时器
变得不可达就可以被回收，所以在循环中使用 `time.After` 不再泄漏。
在非常热的循环中，可复用的 `time.NewTimer` 仍然更便宜，但它现在是一种
优化，而不是正确性修复。

`time.After` 真正的局限是作用范围：它只让*这一次等待*超时。它无法
告诉通道另一侧的代码停止工作，也不会跨函数或进程边界传播。那正是
`context` 的用途 —— 而 `ctx.Done()` 只是你放进同一个 `select` 的
另一个通道。

## 3. `default`：拒绝等待

加入 `default` 会让 `select` 变为非阻塞。它只运行第 1 遍：如果没有
分支就绪，`default` 立即执行。

```go
select {
case v := <-ch:
    return v, true
default:
    return 0, false   // 没有就绪 —— 不要阻塞
}
```

这是*尝试*形式 —— 单次尝试，通道版的 `TryLock`。有两种形态能很好地
使用它：机会性地排空通道，以及不得在缓冲区满时阻塞的发送（丢弃指标，
而不是阻塞请求路径）。

有一种形态用得很糟：`for { select { …; default: } }` 且 default 分支
里什么也没有。那是一个自旋循环，烧掉一个核心，每秒成千上万次地问
“有东西了吗？”。如果你想等待，去掉 `default`，让运行时停靠 goroutine
—— 这正是 `select` 的全部意义。

## 4. `nil` 通道关闭分支

`nil` 通道会永远阻塞，所以读取它的 `select` 分支永远不会被选中。
因此，给通道变量赋 `nil` 就是*禁用一个分支*的方法，也是排空两条
结束时间不同的流的惯用方式：

```go
for a != nil || b != nil {
    select {
    case v, ok := <-a:
        if !ok { a = nil; continue }   // a 已结束；停止在它上面 select
        use(v)
    case v, ok := <-b:
        if !ok { b = nil; continue }
        use(v)
    }
}
```

没有 `a = nil`，关闭的通道就*总是*就绪，并以循环能自旋的速度返回
零值 —— 一个看起来像正常程序的忙循环。

## 常见陷阱

- **没有分支的 `select {}` 会永远阻塞。** 在服务器的 `main` 中偶尔
  是有意为之；通常是错误。
- **关闭的通道总是就绪。** 在循环中，作用于已关闭通道的分支会饿死
  其他分支并自旋。用 comma-ok 检测关闭，并把通道置 `nil`。
- **只有被选中分支的表达式会生效**，但*每个*分支的通道表达式都会在
  等待之前求值一次 —— 包括 `time.After(d)`，所以计时器在到达 `select`
  时就启动了，而不是在选中分支时。
- **带 `default` 的 `select` 与其说是“检查”通道，不如说是采样它；
  答案立刻就是过时的。永远不要基于反复采样构建逻辑。
- **分支内的 `break` 只跳出 `select`，而不是外层的 `for`。** 使用带
  标签的 break 或 `return`。

## 练习列表

- **select1** —— 返回两条通道中先有值的那一个，并观察两者都就绪时的
  随机选择。
- **select2** —— 让接收与 `time.After` 赛跑，添加截止时间。
- **select3** —— 添加 `default` 实现非阻塞尝试，并思考何时轮询是
  合理的。

## 来源参考

- [Go 规范：Select 语句](https://go.dev/ref/spec#Select_statements) ——
  均匀随机选择是规范规定的，不是实现的偶然
- [`src/runtime/select.go`](https://github.com/golang/go/blob/master/src/runtime/select.go)
  —— `selectgo`，置换后的轮询顺序，以及避免在每个通道入队时发生
  死锁的加锁顺序
- [Go 1.23 发布说明：计时器](https://go.dev/doc/go1.23#timer-changes) ——
  为什么 `time.After` 泄漏的建议已过时
- [Go by Example：Select](https://gobyexample.com/select) ·
  [超时](https://gobyexample.com/timeouts) ·
  [非阻塞通道操作](https://gobyexample.com/non-blocking-channel-operations)

**下一篇：[sync](../sync/) →** —— 当状态确实共享、通道是错误工具的时候。
