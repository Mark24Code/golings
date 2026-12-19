## select3 — 用 default 实现非阻塞

```go
select {
case v := <-ch:
    return v, true
default:
    return 0, false // 没有就绪 —— 不要阻塞
}
```

**为什么可行**

- 当**没有**其他分支就绪时，`default` 分支会立即运行，所以 `select`
  从不阻塞。`tryReceive` 如果有值在等待就报告 `(value, true)`，否则
  报告 `(0, false)`。

**底层原理**

- `default` 让 `selectgo` 只运行它的第一遍 —— 以随机顺序轮询分支，
  如果都不行，就采用 default 而不是入队并停靠。这就是为什么它对
  单次尝试很便宜，而在紧密循环中却是灾难：每次迭代都是一次完整的
  轮询，且 goroutine 从不交出 CPU。

**常见错误**

- `for { select { case v := <-ch: …; default: } }` —— 一个自旋循环，
  每秒数百万次地问“有东西了吗？”，占满一个核心。如果你想等待，删掉
  `default`，让运行时停靠 goroutine。

**关键细节：** `default` 在发送侧同样有效 —— 当缓冲区满时丢弃工作
而不是阻塞的标准方式（指标、尽力而为的通知）。无论哪种方式，答案都是
一次**采样**：它返回的瞬间就已过时，所以永远不要基于反复轮询构建逻辑。

**另见：** select1（阻塞选择）· channels1（“满”的含义）·
safety1（轮询的状态通常更适合用锁）· [select 章节](../README.md)

**参考资料**

- Go 规范 — Select 语句: https://go.dev/ref/spec#Select_statements
- Go by Example — 非阻塞通道操作: https://gobyexample.com/non-blocking-channel-operations
