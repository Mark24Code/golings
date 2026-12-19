## concurrent3 — 通过通道发送和接收

```go
go func() {
    messages <- "Hello"
    messages <- "World"
    close(messages)
}()
for msg := range messages { ... } // 接收直到通道关闭
```

**为什么可行**

- 一个 goroutine **发送**两个字符串然后关闭通道；主 goroutine 对它进行
  **range 遍历**，接收每个值，直到关闭结束循环。

**底层原理**

- 该通道是无缓冲的，所以没有地方存储值：运行时把它直接从发送者的栈复制到
  接收者的栈，并唤醒接收者。谁先到谁就停驻在通道的发送或接收队列中。这次交接
  也是一条内存模型边——发送者在发送之前做的一切，在接收之后对接收者可见。

**常见错误**

- 忘记 `close`。`range` 在*已关闭*时结束，而不是在*已读空*时结束，所以循环
  会永远阻塞等待第三个值，程序会以
  `all goroutines are asleep - deadlock!` 结束。

**关键细节：** 这是 concurrent2 的替代方案——不是两个 goroutine 共享变量并保护
它，而是一方把值交出去，交接*就是*同步。没有共享状态，无需加锁。只有发送者
关闭；关闭通道的接收者会破坏生产者。

**另见：** channels1（缓冲）· channels2（方向类型）·
safety3（谁有权关闭）· [goroutine 章节](../README.md)

**参考资料**

- Go 规范 — 通道类型: https://go.dev/ref/spec#Channel_types
- Go 内存模型 — 通道: https://go.dev/ref/mem#chan
- Go 之旅 — 通道: https://go.dev/tour/concurrency/2
