## logingest1 — 调用方可以匹配的哨兵错误

```go
func (e Event) Validate() error {
	switch {
	case e.Source == "":
		return fmt.Errorf("%w: source is empty", ErrInvalidEvent)
	case !slices.Contains(Levels, e.Level):
		return fmt.Errorf("%w: level %q is not one of %v", ErrInvalidEvent, e.Level, Levels)
	case e.Message == "":
		return fmt.Errorf("%w: message is empty", ErrInvalidEvent)
	case e.At.IsZero():
		return fmt.Errorf("%w: at is the zero time", ErrInvalidEvent)
	}
	return nil
}
```

**为什么可行**

- `%w` 是包装而不是单纯格式化。`fmt.Errorf("%w: …", ErrInvalidEvent)` 会构造一个新错误，其文本指明出错的字段，而 `errors.Is(err, ErrInvalidEvent)` 仍然返回 true——一个错误值同时承载契约的两部分。
- 单个哨兵错误让调用方的负担很小。第三阶段的 HTTP 处理器只需一次 `errors.Is` 检查就能把*任何* `ErrInvalidEvent` 映射为 `400 Bad Request`，而不必枚举五种不同的错误类型。
- 对包级 `Levels` 切片使用 `slices.Contains`，可以把封闭集合集中在一处。第六阶段的 slog 处理器读取的是同一个切片。

**关键细节：**使用 `e.At.IsZero()`，而不是 `e.At == time.Time{}`。用 `==` 比较 `time.Time` 还会比较单调时钟读数和位置指针，因此表示同一时刻的两个时间可能比较为不相等。`IsZero` 问的是唯一一个真正有明确定义的问题。

**关键细节：**这个练习是第一个横跨同一个包中两个文件的练习。`go test ./exercises/capstone/logingest1/event_test.go` 会以 `undefined: Event` 失败——文件列表只会编译其中列出的文件。Golings 在 `info.toml` 中把该练习标记为 `pkg = true`，并向工具链传入整个目录。

**参考资料**

- Go blog — Working with Errors in Go 1.13: https://go.dev/blog/go1.13-errors
- pkg.go.dev — errors.Is: https://pkg.go.dev/errors#Is
- pkg.go.dev — time.Time.IsZero: https://pkg.go.dev/time#Time.IsZero
