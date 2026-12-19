## channels2 — 通道方向

```go
func produce(out chan<- int, n int) { ... close(out) } // 只发送
func consume(in <-chan int) []int   { for v := range in ... } // 只接收
```

**为什么可行**

- `chan<- int` 是**只发送**通道；`<-chan int` 是**只接收**通道。普通的
  `chan int` 可以转换为其中任一种。在签名中声明方向可以记录意图，
  并让编译器强制执行。

**底层原理**

- 这种限制纯粹是同一 `hchan` 在类型系统上的一种视图；没有运行时开销，
  也不会产生第二个通道。转换是单向的——你无法从 `<-chan T` 恢复出
  双向的 `chan T`，这正是该保证能沿着整个调用链成立的原因。

**常见错误**

- 从类似构造函数的函数中返回双向 `chan T`。调用方随后可以关闭
  它并不拥有的通道，而仍在发送的生产者会以 `send on closed channel`
  触发 panic。应返回 `<-chan T`；扇入和流水线练习正是这样做的。

**关键细节：** 方向把"只有所有者才能关闭"的约定变成了**编译错误**
——`consume` 字面上就不能关闭或发送。默认在所有地方优先使用带方向的
参数；这样签名就能说明每一方持有管道的哪一端。

**另见：** channels1（缓冲） · safety3（它防止的 panic） ·
concpat2 / concpat3（`<-chan T` 返回类型） ·
[通道章节](../README.md)

**参考资料**

- Go 规范 —— 通道类型：https://go.dev/ref/spec#Channel_types
- Effective Go —— 通道：https://go.dev/doc/effective_go#channels
- Go by Example —— 通道方向：https://gobyexample.com/channel-directions
