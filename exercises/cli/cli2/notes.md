## cli2 — 位置参数

```go
if err := fs.Parse(args); err != nil {
    return ""
}
return fs.Arg(0) // 不存在时返回 ""
```

**为什么可行**

- `Parse` 之后，剩下的就是位置参数。`fs.Args()` 返回全部位置参数，
  `fs.Arg(0)` 返回第一个——或者在没有时返回 `""`，因此不需要边界检查。

**底层原理**

- 解析**在第一个非标志参数处停止**。在 `["-v", "build", "./..."]` 中，
  `build` 结束了标志部分，所以它后面任何形似标志的内容都被当作位置
  参数。这是有意为之——正是它让子命令能拥有自己的标志——但这意味着
  除非分阶段解析，否则标志必须放在位置参数之前。

**常见错误**

- 对布尔值写 `-v true`。布尔值应写 `-v` 或 `-v=true`；带空格的形式
  会把 `true` 变成位置参数，并静默地让标志保持为 false。

**关键细节：** 子命令只是嵌套的 FlagSet——对 `fs.Arg(0)` 做 switch，
然后用该命令全新的 `FlagSet` 解析 `fs.Args()[1:]`。`go`、`docker`
和 `kubectl` 就是这样组织的，无需依赖。

**另见：** cli1（定义标志） · di1（可测试的 `run(args, stdout)`） ·
[本章](../README.md)

**参考资料**

- pkg.go.dev —— FlagSet.Args：https://pkg.go.dev/flag#FlagSet.Args
- Go by Example —— 子命令：https://gobyexample.com/command-line-subcommands
