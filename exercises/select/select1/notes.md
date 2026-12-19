## select1 — 等待多个通道

```go
select {
case v := <-a:
    return v
case v := <-b:
    return v
}
```

**为什么可行**

- `select` 阻塞直到它的**一个**分支可以继续，然后运行该分支。所以
  `firstReady` 会返回 `a` 或 `b` 中先有值的那个。

**底层原理**

- 编译器把它降为 `runtime.selectgo`，其做两遍：它以**随机排列**的
  顺序轮询各分支，寻找可以继续的一个；如果都不行，它就把 goroutine
  加入*每条*通道的等待队列并停靠。第一条就绪的通道会唤醒它，运行时
  再将其从其他队列中移除。等待中的 `select` 不消耗 CPU。

**常见错误**

- 把分支顺序当作优先级 —— “先检查紧急通道”。就绪的分支按均匀随机
  选择。要实现真正的优先级，先在带 `default` 的 `select` 中尝试紧急
  通道，然后再回退到完整的 `select`。

**关键细节：** 每个分支的通道表达式都会在等待之前预先求值一次 ——
一旦其中一个是 `time.After(d)`，这点就很重要。没有就绪分支也没有
`default` 的 `select` 会阻塞；空的 `select {}` 永远阻塞；作用于 `nil`
通道的分支永远不会被选中，这正是关闭分支的方法。

**另见：** select2（超时）· select3（`default`）· context1（把 `ctx.Done()`
作为分支）· [select 章节](../README.md)

**参考资料**

- Go 规范 — Select 语句: https://go.dev/ref/spec#Select_statements
- src/runtime/select.go — `selectgo`:
  https://github.com/golang/go/blob/master/src/runtime/select.go
- Go by Example — Select: https://gobyexample.com/select
