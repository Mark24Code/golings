## channels1 — 缓冲通道

```go
ch := make(chan int, len(vals)) // 大小为 len(vals) 的缓冲区
for _, v := range vals { ch <- v }
close(ch)
for v := range ch { out = append(out, v) } // 一直取出直到关闭
```

**为什么可行**

- `make(chan int, n)` 给通道分配了大小为 `n` 的**缓冲区**，因此 `n` 次发送
  无需接收者等待即可成功。在 `close(ch)` 之后，`for v := range ch` 会接收
  所有已缓冲的值，然后停止。

**底层原理**

- 缓冲区是一个环：由 `n` 个槽位组成的数组，加上发送索引、接收索引、
  计数和一把互斥锁。有空间的发送会把值复制到 `sendx` 指向的槽位并返回；
  没有空间的发送则把 goroutine 停在通道的发送队列中。容量为 0 时根本
  没有数组，这就是为什么这个单 goroutine 循环的无缓冲版本会死锁——
  没有第二个 goroutine 来接收值。

**常见错误**

- 为了让程序"变快"而调整缓冲区大小。容量是背压决策，不是速度调节钮：
  大缓冲区只会推迟慢消费者暴露出来的时刻，代价是内存和延迟。

**关键细节：** 你必须 `close`，否则 `range` 会永远阻塞。只有发送方
才能关闭。向已关闭的通道发送会 panic，关闭两次也会 panic，而从已关闭
的通道接收会先排空缓冲区，然后永远返回零值且 `ok == false`。

**另见：** concurrent3（无缓冲交接） · channels2（方向） ·
select3（非阻塞发送/接收） · [通道章节](../README.md)

**参考资料**

- Go 规范 —— 通道类型：https://go.dev/ref/spec#Channel_types
- src/runtime/chan.go —— `hchan`、`chansend`、`chanrecv`：
  https://github.com/golang/go/blob/master/src/runtime/chan.go
- Go 之旅 —— 缓冲通道：https://go.dev/tour/concurrency/3
