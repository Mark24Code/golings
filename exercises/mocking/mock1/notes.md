## mock1 — spy 记录交互

```go
func Alert(n Notifier, temp, threshold int) {
    if temp > threshold {
        n.Notify("too hot")
    }
}

type spyNotifier struct{ messages []string }

func (s *spyNotifier) Notify(msg string) { s.messages = append(s.messages, msg) }
```

**为什么可行**

- `Alert` 没有返回值——通知**就是**行为。spy 记录每一次调用，所以测试可以断言
  温度高于阈值时告警触发了，而温度不高于阈值时保持静默。

**深入理解**

- spy 需要**指针接收者**，并且必须以 `&spyNotifier{}` 传递。如果使用值接收者，
  `append` 会写入结构体的副本，测试会看到空切片——一个静默地什么也没记录的替身。

**常见错误**

- 只测试触发的情况。静默的情况才能捕获比较方向写反（写成 `<` 而不是 `>`）或
  缺少保护条件的问题，而且只需三行代码。

**关键细节：** 手写替身不需要库。`_test.go` 文件中的十行代码就能给你想要的记录——
而且因为过度指定手写起来很烦，这些测试往往断言行为而不是调用序列。

**另见：** mock2（返回数据的 stub） · di3（注入什么） ·
testadv1（表驱动用例） · [本章](../README.md)

**参考资料**

- Learn Go with Tests — Mocking: https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/mocking
- pkg.go.dev — testing: https://pkg.go.dev/testing
