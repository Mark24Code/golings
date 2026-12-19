## logingest7 — SplitN，以及模糊测试不变量而不是具体答案

```go
func ParseLine(line string, at time.Time) (Event, error) {
	parts := strings.SplitN(line, LineSeparator, 3)
	if len(parts) != 3 {
		return Event{}, fmt.Errorf("%w: want %d fields separated by %q, got %d",
			ErrInvalidEvent, 3, LineSeparator, len(parts))
	}

	e := Event{
		Source:  strings.TrimSpace(parts[0]),
		Level:   strings.TrimSpace(parts[1]),
		Message: strings.TrimSpace(parts[2]),
		At:      at,
	}
	if err := e.Validate(); err != nil {
		return Event{}, err
	}
	return e, nil
}
```

**为什么可行**

- `n = 3` 的 `SplitN` 同时完成两件事。它在第二个分隔符之后停止拆分，因此包含 `|` 的消息会完整保留——并且它给出一个有界的长度，可以在索引前检查。
- 把字段规则委托给 `Event.Validate`，意味着文本路径和第三阶段的 JSON 路径不会出现分歧。关于“有效事件”只有一种定义，但有两条进入路径。
- 返回 `Event{}` 的同时返回非 nil 错误，而不是返回部分填充的事件，消除了“忽略错误的调用方是否还会得到半可用内容”的问题。他们得到的是零值，而 `Validate` 也会拒绝它。

**关键细节：**在这里使用 `strings.Split` 就是一个等待输入的 panic。`Split("api", "|")` 只返回一个元素，而它上面的 `parts[2]` 会引发 `index out of range`。在日志摄取器中，“输入”意味着代理发送的任何内容，最终意味着任何东西。长度检查不是防御性编程——它就是解析本身。

**关键细节：**模糊测试目标不能断言期望值，因为模糊测试器自己发明输入，没有人预先知道答案。它断言的是**不变量**——对所有输入都成立的性质：

1. 它从不 panic（这是隐式的：panic 会使目标失败），以及
2. 当它报告成功时，事件确实是有效的。

第二条会在面对桩实现时立即失败。不变量也是模糊测试值得在解析器上运行的原因：`go test -fuzz=FuzzParseLine` 每分钟探索数百万个输入，任何破坏性质的输入都会被写入 `testdata/fuzz/`，并在之后永远作为普通单元测试重放。

**关键细节：**基准测试使用 `for b.Loop()`（Go 1.24），而不是 `for i := 0; i < b.N; i++`。`b.Loop` 会在迭代之间保持循环变量和被基准测试的值存活，因此编译器无法把调用优化掉，而且它会为你处理围绕准备工作的计时器。旧写法仍然有效；新写法更难写出有误导性的基准测试。

**参考资料**

- pkg.go.dev — strings.SplitN: https://pkg.go.dev/strings#SplitN
- Go — Fuzzing tutorial: https://go.dev/doc/tutorial/fuzz
- Go blog — Fuzzing is Beta Ready: https://go.dev/blog/fuzz-beta
- pkg.go.dev — testing.B.Loop: https://pkg.go.dev/testing#B.Loop
