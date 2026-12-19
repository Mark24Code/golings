## iter4 — 用 iter.Pull 驱动序列

```go
func zip(a, b iter.Seq[string]) []string {
    next, stop := iter.Pull(b)
    defer stop()

    var out []string
    for x := range a {
        y, ok := next()
        if !ok {
            break // b 已耗尽
        }
        out = append(out, x+y)
    }
    return out
}
```

**为什么可行**

- `iter.Pull` 把推式迭代器（`iter.Seq`）转换成一对由你自己调用的 `next`/`stop`。
  这正是锁步工作所需要的：`a` 的每个元素对应 `b` 的一个值，`ok == false` 告诉你
  `b` 何时耗尽。

**底层原理**

- `range` 循环从头到尾驱动一个迭代器——你无法暂停它。有问题的版本在遍历 `a` 的
  循环**内部**遍历 `b`，每一轮都重新开始它，所以每一对都使用 `b` 的第一个元素，
  而且没人注意到结束。`Pull` 把生产者作为协程运行，并一次一个值地恢复它。

**常见错误**

- 跳过 `defer stop()`。暂停的生产者会一直存活，直到被停止或回收，所以省略它会泄漏
  协程。`stop` 之后，`next` 会永远返回 `false`。

**关键细节：** `iter.Pull2` 对 `Seq2` 做同样的事。当消费者需要控制时——zip、
合并已排序序列、前瞻——请使用 `Pull`；其他情况下坚持用 `range`，因为它更简单且
不会泄漏。

**另见：** iter1 · iter3 · modern3（推式一侧）· select1（合并的通道版本）·
[本章](../README.md)

**参考资料**

- pkg.go.dev — iter.Pull：https://pkg.go.dev/iter#Pull
- Go 博客 — 基于函数类型的 range：https://go.dev/blog/range-functions
