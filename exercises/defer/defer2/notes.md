## defer2 — 每条路径上的清理

```go
func process(r *Resource, early bool) {
    defer r.Close() // 无论函数以哪种方式返回都会运行

    if early {
        return
    }
    // ... 更多工作 ...
}
```

**为什么可行**

- 被推迟的调用在**函数**返回时运行，而不是在代码块结束时——所以提前
  的 `return` 和正常的返回都会释放资源。没有 `defer`，提前路径就会
  泄漏它。

**底层原理**

- 被推迟的调用也会在 **panic** 展开调用栈时运行，这正是 `defer` 成为
  Go 中唯一可靠清理方式的原因：没有 `finally`、没有析构函数、没有
  RAII。从 Go 1.14 起，大多数 defer 是开放编码的（内联到每条返回
  路径上），所以直线代码中的 `defer` 只花费几纳秒。

**常见错误**

- 在循环内部 defer。栈在*函数*返回时而非每次迭代时展开，所以
  `for … { f, _ := os.Open(…); defer f.Close() }` 会一直持有所有文件
  描述符直到函数结束。把循环体移到单独的函数中。

**关键细节：** 惯用法是获取 → 检查错误 → `defer` 释放，顺序就是如此。
在错误检查之前 defer 会在 `nil` 值上调用 `Close`。而且写入者上被推迟
的 `Close` 会丢弃其错误——当写入必须持久化时，把它捕获到命名返回值中。

**另见：** defer1（LIFO 与参数求值） · sync1（`defer mu.Unlock()`） ·
files1 · logingest6（关闭路径） · [本章](../README.md)

**参考资料**

- Effective Go —— Defer：https://go.dev/doc/effective_go#defer
- Go 1.14 发行说明 —— 开放编码的 defer：https://go.dev/doc/go1.14#runtime
