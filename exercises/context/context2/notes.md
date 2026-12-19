## context2 — 用 WithTimeout 设置截止时间

```go
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
defer cancel()

select {
case <-time.After(d):
    return nil
case <-ctx.Done():
    return ctx.Err() // 即 context.DeadlineExceeded
}
```

**为什么可行**

- `context.WithTimeout` 返回一个在该时长后**自行**取消的 context。当它触发时，
  `ctx.Done()` 关闭，`ctx.Err()` 报告 `context.DeadlineExceeded`。

**底层原理**

- `WithTimeout(parent, d)` 就是 `WithDeadline(parent, time.Now().Add(d))`，而
  所得的 `timerCtx` 是一个普通的 `cancelCtx`，带一个调用自身 cancel 的
  `time.AfterFunc`。所以超时和手动取消以同样的方式关闭同一个通道——只有
  `Err()` 能区分它们。派生的截止时间只能缩短：在一个还剩 5 秒的 context 上
  调用 `WithTimeout(ctx, time.Hour)`，仍然会在 5 秒后触发。

**常见错误**

- 用 `==` 比较。到错误跨过几层到达你手里时，通常已经被包装了，所以要用
  `errors.Is(err, context.DeadlineExceeded)`。（这个练习的测试直接比较，因为
  没有任何包装。）

**关键细节：** `DeadlineExceeded` 表示定时器触发了；`Canceled` 表示有人调用了
`cancel`。在 `WithTimeout` 上仍然要 `defer cancel()`——它会立即释放定时器并
分离子 context，而不是等到截止时间。两个错误都满足 `net.Error` 的超时接口，
这就是为什么 HTTP 客户端会呈现“context deadline exceeded”。

**另见：** select2（一个*不会*传播的超时）· context1（取消机制）·
httpsrv3 / logingest6（服务器中的截止时间）· [context 章节](../README.md)

**参考资料**

- pkg.go.dev — context.WithTimeout: https://pkg.go.dev/context#WithTimeout
- src/context/context.go — `timerCtx`:
  https://github.com/golang/go/blob/master/src/context/context.go
- Go 博客 — Context: https://go.dev/blog/context
