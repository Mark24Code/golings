## select2 — 使用 time.After 的超时

```go
select {
case v := <-ch:
    return v, true
case <-time.After(d):
    return 0, false // 值到达前 d 已经过去
}
```

**为什么可行**

- `time.After(d)` 返回一个通道，在 `d` 之后送达一个值。在 `select`
  中让它与 `<-ch` 赛跑意味着：如果值先到就取值，否则在计时器触发时
  放弃。

**底层原理**

- 计时器是在 `select` 求值其分支表达式时注册到运行时的计时器堆中的，
  而不是在选中分支时。在 Go 1.23 之前，该计时器会保留到触发为止 ——
  这就是过去在循环中推荐 `time.NewTimer` 加 `Stop` 的原因。从 1.23 起，
  不可达的计时器可以立即回收，所以在循环中使用 `time.After` 不再泄漏；
  可复用的计时器现在是一种优化，而不是修复。

**常见错误**

- 以为超时停止了工作。它并没有：生产者 goroutine 仍在运行，如果它向
  一个已经无缓冲、没人接收的通道发送，它会永远停靠 —— 造成泄漏。
  给生产者一个带缓冲的通道，或一个它监听的 context。

**关键细节：** 这个模式只让*一次等待*超时。它无法跨函数或进程边界
传播，也无法告诉另一侧停止。那正是 `context` 的工作 —— 而
`ctx.Done()` 只是同一个 `select` 中的又一个分支。

**另见：** select1（选择）· context2（`WithTimeout`，可传播的版本）·
concpate3（被遗弃的生产者造成的泄漏）· [select 章节](../README.md)

**参考资料**

- Go 1.23 发布说明 — 计时器变更: https://go.dev/doc/go1.23#timer-changes
- pkg.go.dev — time.After: https://pkg.go.dev/time#After
- Go by Example — 超时: https://gobyexample.com/timeouts
