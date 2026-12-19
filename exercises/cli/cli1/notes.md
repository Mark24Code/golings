## cli1 — 用 FlagSet 解析标志

```go
fs := flag.NewFlagSet("greet", flag.ContinueOnError)
name := fs.String("name", "world", "who to greet")
count := fs.Int("count", 1, "how many times")
if err := fs.Parse(args); err != nil {
    return "", 0
}
return *name, *count
```

**为什么可行**

- `FlagSet` 解析**显式切片**，所以该函数可以在测试中用任意参数调用。
  定义函数返回指针，因为值在 `Parse` 运行之前不存在。

**底层原理**

- 包级的 `flag.String`/`flag.Parse` 注册到 `flag.CommandLine`，这是
  一个读取 `os.Args` 的全局变量。该全局变量无法被传入测试输入，而且
  重复注册同名标志会 **panic**——所以使用它的辅助函数不能被两个测试
  调用。

**常见错误**

- 选择 `flag.ExitOnError`（`flag.CommandLine` 的默认值）。错误输入的
  测试随后会调用 `os.Exit(2)` 并杀死测试二进制。`ContinueOnError`
  则返回错误，这正是它可测试的原因。

**关键细节：** `fs.StringVar(&cfg.Name, "name", ...)` 绑定到结构体
字段而不是返回指针——对真实工具来说通常更整洁。自定义类型实现
`flag.Value`（`String`/`Set`），并用 `fs.Var` 注册。

**另见：** cli2（位置参数） · di1（注入输出） · errors1 ·
[本章](../README.md)

**参考资料**

- pkg.go.dev —— flag.FlagSet：https://pkg.go.dev/flag#FlagSet
- Go by Example —— 命令行标志：https://gobyexample.com/command-line-flags
