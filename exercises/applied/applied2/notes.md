## applied2 — 并发安全的存储

```go
func (s *Store) Set(key string, val int) {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.m[key] = val
}
```

**为什么可行**

- 互斥锁串行化了每次对映射的访问，因此并发的 `Set` 和 `Get` 调用不会
  发生竞争。`Get` 使用逗号-ok，并对缺失的键返回 `ErrNotFound`，所以
  调用方能区分"不存在"和"存储的零值"。

**底层原理**

- 二十行里有六个想法：互斥锁紧挨着它所保护的数据；接收者是**指针**，
  因为值接收者会复制锁，保护不了任何东西；存在 `NewStore` 是因为
  `nil` 映射写入时会 panic；映射是**未导出的**，所以没有能跳过锁的
  入口；逗号-ok 区分不存在与零值；哨兵错误让调用方可以使用
  `errors.Is`。

**常见错误**

- 从 getter 返回内部映射（或它持有的切片）。这会把锁所保护的正是那个
  东西交出去——调用方随后在另一个 goroutine 写入时无同步地读取它。
  应返回副本。

**关键细节：** 这就是 Go 中每个缓存、注册表和内存索引的形态。扩大规模：
读占主导时用 `RWMutex`（safety1），单个锁成为瓶颈时分片，一旦任何
操作可能阻塞就在方法上加入 `context`。用 `-race` 运行它——未加锁的
路径在暴露之前是看不见的。

**另见：** sync1（互斥锁） · safety1（`RWMutex`） · maps3（逗号-ok） ·
errors2（哨兵错误） · logingest2 · [本章](../README.md)

**参考资料**

- pkg.go.dev —— sync.Mutex：https://pkg.go.dev/sync#Mutex
- 数据竞争检测器：https://go.dev/doc/articles/race_detector
