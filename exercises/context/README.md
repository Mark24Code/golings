# Context

`select2` 在超时后放弃了等待，但通道另一侧的工作仍在继续：查询仍在运行，连接
保持打开，goroutine 仍然完成并把结果交到一个没人读取的地方。放弃结果不等于取消。

`context.Context` 是取消信号*进入*工作的方式。它是一个不可变的值，你把它作为
每个可能阻塞的调用的第一个参数传入，携带三样东西：一个在调用方放弃时关闭的
`Done()` 通道、一个说明原因的 `Err()`，以及一个可选的截止时间。调用方下面的
一切——你自己的 goroutine、`database/sql`、`net/http`、gRPC——都监视这同一个
通道，所以一次 `cancel()` 就会解开整棵树。

## 1. 树，以及取消如何传播

Context 通过派生构建。每个 `With…` 调用包装一个父 context 并返回一个子 context
以及一个 `cancel` 函数：

```go
ctx, cancel := context.WithCancel(context.Background())
defer cancel()
```

```mermaid
flowchart TB
  BG["context.Background()"] --> C["WithCancel → ctx (Done, Err)"]
  C --> T["WithTimeout(2s)"]
  C --> V["WithValue(user)"]
  T --> H["处理器"]
  V --> Q["数据库查询"]
```

```ascii
context.Background()
  |
  +-- WithCancel -> ctx (Done chan, Err)
        |
        +-- WithTimeout(2s) -> 处理器
        +-- WithValue(user) -> 数据库查询
```

在内部，一个 `cancelCtx` 持有一组子 context。`cancel()` 关闭它自己的 `Done`
通道，在 `Err` 中记录原因，然后遍历这个集合，深度优先地取消每个子 context。
取消只向**下**流动——取消子 context 永远不会影响父 context——而当父 context
被取消时，子 context 也会被取消。一旦被取消，context 就保持已取消状态；没有
重置。

`Background()` 是根：永远不会被取消，没有截止时间，没有值。`TODO()` 是同样的
东西，只是给读者的信息不同——“这里应该有一个 context，我还没有接上”。

## 2. 监视 `Done()`

context 好不好，取决于检查它的代码。有两种形态。

**阻塞型工作**把 `ctx.Done()` 和真正的工作一起放进 `select`——这就是
`context1` 和 `context2`：

```go
select {
case res := <-work:
    return res, nil
case <-ctx.Done():
    return zero, ctx.Err()
}
```

**CPU 密集型循环**没有可阻塞的地方，所以在分块之间轮询：

```go
for _, item := range items {
    if err := ctx.Err(); err != nil {
        return err
    }
    process(item)
}
```

`Done()` 返回一个**被关闭**而不是被发送的只接收通道——这就是为什么所有监视者
会同时被释放，以及为什么再次接收会立即返回。一个返回 `nil` 的 `Done()`（就像
`Background()` 给出的那样）在 `select` 中会永远阻塞，这恰好是你想要的“永远不
取消”行为。

## 3. 截止时间就是带定时器的取消

`WithTimeout(parent, d)` 就是 `WithDeadline(parent, time.Now().Add(d))`，而
`timerCtx` 是一个带 `time.AfterFunc` 的 `cancelCtx`，该定时器会调用它自己的
cancel。所以超时会产生与手动取消相同的 `Done()` 关闭——只有 `Err()` 能区分
它们：

- `context.DeadlineExceeded`——定时器触发了。
- `context.Canceled`——有人调用了 `cancel()`。

用 `errors.Is(err, context.DeadlineExceeded)` 比较，而不是 `==`，因为错误到达
你手里时通常已经被包装过了。两者都满足 `net.Error` 的超时接口，这就是为什么
HTTP 客户端面对慢服务器时会返回“context deadline exceeded”。

**始终 `defer cancel()`，即使是在 `WithTimeout` 上。** `cancel` 会释放定时器
并立即把子 context 从父 context 的子集合中分离。跳过它会让子 context（以及它
引用的所有东西）一直存活到截止时间过去；`go vet` 的 `lostcancel` 检查正是为了
发现这个问题，因为这个泄漏很容易写出，而且对测试不可见。

派生的截止时间只能缩短，永远不能延长：在一个还剩 5 秒的 context 上调用
`WithTimeout(ctx, time.Hour)`，仍然会在 5 秒后触发。

## 4. 值：仅限请求作用域

```go
type ctxKey string
const userKey ctxKey = "user"

ctx := context.WithValue(ctx, userKey, "alice")

user, ok := ctx.Value(userKey).(string)   // comma-ok — 它可能不存在
```

`WithValue` 向链中前插一个不可变的键/值节点，`Value` 沿链向上走到根部，用 `==`
比较键。这带来两个后果：查找在链深度上是线性的（几个值没问题，但别当存储用），
并且键的*类型*也是比较的一部分。

为键使用**未导出的命名类型**，就像 `context3` 那样。一个 `string` 键会与任何
恰巧也选了 `"user"` 的其他包冲突；未导出的 `ctxKey` 无法在你的包外构造，所以
冲突不可能发生。

什么内容该放进去：跨越 API 边界、由中间件（而不是调用方）提供的请求作用域数据。
追踪 ID 和请求 ID、已认证的用户、日志记录器。什么不该放：函数完成其工作所需
的任何东西。那些是参数。一个行为依赖其签名中看不到的值的函数，是没人能正确
调用的函数。

从 Go 1.21 起，`context.WithoutCancel`、`WithDeadlineCause` 和 `AfterFunc` 覆盖
了那些尴尬的情况——把后台写入从一个即将结束的请求中分离，或者给取消附加一个
原因（`context.Cause(ctx)`）。

## 常见陷阱

- **`ctx` 是第一个参数，命名为 `ctx`，绝不存储在结构体中。** 例外情况（本身
  就*是*请求的结构体，比如 `http.Request`）使用 `WithContext` 并返回一个副本。
- **绝不要传 `nil` context。** 在接线阶段传 `context.TODO()`。
- **取消是协作式的。** 运行时不会中断任何 goroutine；一个从不检查 `ctx` 的
  循环，无论触发多少次取消，都会运行到结束。
- **一个已取消的 context 会毒化由它派生的一切。** 从一个已取消的父 context
  派生新的超时，得到的是一个已经取消的子 context——这正是 `WithoutCancel`
  存在的原因。
- **不要把 `Done()` 当作通用的事件总线。** 一次关闭，一个方向，一种含义：
  停止。

## 练习列表

- **context1** — 当 `ctx.Done()` 关闭时从循环返回，由另一个 goroutine 的
  `WithCancel` 驱动。
- **context2** — 让工作与 `WithTimeout` 截止时间赛跑并返回 `ctx.Err()`，区分
  `DeadlineExceeded` 与 `Canceled`。
- **context3** — 用一个防冲突的未导出键类型和逗号-ok 断言把请求作用域的值读
  回来。

## 来源参考

- [Go 博客：Go 并发模式：Context](https://go.dev/blog/context)——最初的
  设计理念
- [`src/context/context.go`](https://github.com/golang/go/blob/master/src/context/context.go)
  ——`cancelCtx.children`、`propagateCancel` 和 `timerCtx`
- [pkg.go.dev：context](https://pkg.go.dev/context) ·
  [`WithoutCancel`](https://pkg.go.dev/context#WithoutCancel) ·
  [`Cause`](https://pkg.go.dev/context#Cause)
- [Go Wiki：Contexts 与结构体](https://go.dev/blog/context-and-structs)——
  为什么 `ctx` 是参数而不是字段
- [`go vet` lostcancel 检查](https://pkg.go.dev/cmd/vet)

**下一章：[concurrency_patterns](../concurrency_patterns/) →**——把 goroutine、
通道、`select` 和 `context` 组装成你实际会用到的三种形态。
