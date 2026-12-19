## errors2 — 用 %w 包装

```go
var ErrNotFound = errors.New("not found")

func lookup(id string) error {
    if id == "" {
        return fmt.Errorf("lookup failed: %w", ErrNotFound)
    }
    return nil
}
```

**为什么可行**

- `%w` 把原始错误存储在**新错误内部**，而不是把它压平成文本，因此
  `errors.Is(err, ErrNotFound)` 仍能在新增的上下文之后找到哨兵。

**底层原理**

- 带 `%w` 的 `fmt.Errorf` 返回一个 `*wrapError`，其中携带消息和一个
  `Unwrap() error` 方法。`errors.Is` 反复调用 `Unwrap`，用 `==` 比较每一环
  （或调用自定义的 `Is` 方法），直到匹配或链结束。

**常见错误**

- 用 `err == ErrNotFound` 测试。它只在没有任何包装时才有效——只要有调用者
  添加了上下文，所有这类比较都会失效。`errors.Is` 才是能在包装后继续有效
  的检查。

**关键细节：** 包装是一个 **API 决策**。`%w` 让内部错误成为你包契约的一部分，
因此调用者可以针对它编写 `errors.Is`；`%v` 则刻意将其隐藏。应按错误逐个
选择，而不是凭习惯。

**另见：** errors6（被 `%v` 切断的链）· errors3（`errors.As`）·
errors5（`Join`）· [本章](../README.md)

**参考资料**

- Go blog — Working with Errors in Go 1.13: https://go.dev/blog/go1.13-errors
- pkg.go.dev — errors.Is: https://pkg.go.dev/errors#Is
