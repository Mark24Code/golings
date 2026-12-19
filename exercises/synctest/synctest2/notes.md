## synctest2 — 虚拟时间

```go
go func() {
    time.Sleep(time.Hour)
    close(done)
}()
<-done // 阻塞在这里，这样气泡会把假时钟推进一小时
// time.Since(start) == time.Hour，瞬间完成
```

**为什么可行**

- 在 synctest 气泡内，时间是**虚拟的**：当*每个* goroutine（包括测试的）都持久
  阻塞时，假时钟会跳到下一个待触发的定时器。一小时的休眠随后立即完成——但前提是
  测试 goroutine 自己阻塞。

**底层原理**

- 规则很精确：如果每个气泡内 goroutine 都在等待只有另一个气泡内 goroutine 才能
  送达的东西，那么在当前瞬间什么也不可能发生，所以时钟可以安全地向前跳过。
  `time.Now`、`time.Sleep`、`time.After`、定时器、ticker 和 `context` 截止时间
  都读取这个气泡时钟，它从一个固定时刻开始——所以时间戳也是可复现的。

**常见错误**

- 不阻塞就对经过时间做断言，这正是这里按现状的 bug。测试 goroutine 是可运行的，
  所以气泡没有完全阻塞，时钟永不推进，`time.Since(start)` 是 0。繁忙的 CPU 工作
  有同样的效果——假时钟不会让计算变成瞬间完成。

**关键细节：** 经过的时间**恰好**是 `time.Hour`，而不是近似值。这正是缓存过期、
重试退避、限流器、心跳和优雅关闭宽限期终于可测的原因：微秒级运行时间、零偶发
失败，以及在每台机器上都相同的调度。

**另见：** synctest1（`Wait` 与气泡）· context2（你现在可以测试的截止时间）·
select2（真实时钟下的 `time.After`）· [synctest 章节](../README.md)

**参考资料**

- pkg.go.dev — testing/synctest: https://pkg.go.dev/testing/synctest
- Go 博客 — 用 synctest 测试并发代码: https://go.dev/blog/synctest
- Go issue #67434 — 提案: https://github.com/golang/go/issues/67434
