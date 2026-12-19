## mock2 — stub 驱动两条路径

```go
func WelcomeMessage(f Fetcher, id int) string {
    name, err := f.Fetch(id)
    if err != nil {
        return "Welcome, guest!"
    }
    return fmt.Sprintf("Welcome, %s!", name)
}
```

**为什么可行**

- `Fetch` 返回 `(string, error)`，所以该函数有两条路径。fake 对已知 id 返回
  预设名字，对其他任何 id 返回错误——一个替身，覆盖两个分支。

**深入理解**

- 错误分支正是这种模式值得保留的原因。要在真实数据库上到达它，就意味着故意破坏
  数据库；用 stub 只需要一个未知 id。这正是注入物有所值的地方。

**常见错误**

- 在检查 `err` 之前使用 `name`。当错误非 nil 时，其他结果没有意义——它的值
  是实现返回的任意零值，格式化它会得到 `"Welcome, !"`。

**关键细节：** 对于每个测试行为都会变化的 stub，在替身中保存一个**函数**——
`type stubFetcher struct{ fetch func(int) (string, error) }`——这样每个测试可以
设置自己的行为而无需声明新类型。并且在测试文件中写上
`var _ Fetcher = fakeFetcher{}`，这样接口变化时替身会编译失败。

**另见：** mock1（spy） · di3（注入） · errors1（`(T, error)` 契约） ·
testadv3（用 `httptest` 而不是伪造 HTTP） ·
[本章](../README.md)

**参考资料**

- Learn Go with Tests — Mocking: https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/mocking
- pkg.go.dev — errors: https://pkg.go.dev/errors
