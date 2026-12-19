## process1 — 运行子进程并捕获其输出

```go
out, err := exec.Command(name, args...).Output()
if err != nil {
    return "", err
}
return strings.TrimRight(string(out), "\n"), nil
```

**为什么可行**

- `exec.Command` 构建的是一个 `*Cmd`——它是进程的描述，而不是正在运行的进程。
  `Output` 启动它、收集 stdout、等待它退出，并交回字节。在你调用 `Run`、`Start`、
  `Output` 或 `CombinedOutput` 之前，什么都不会运行。

**底层原理**

- 测试需要一个真实的子进程，所以它们带着一个环境变量标记重新运行**测试二进制
  自身**（`os.Args[0]` 加上 `-test.run=^TestHelperProcess$`）。这正是 `os/exec`
  自身测试使用的模式：不需要 shell，不需要 coreutils，并且在 `go test` 所运行的
  每个平台上行为一致。

**常见错误**

- 随手使用 `CombinedOutput`，然后纳闷为什么 stderr 出现在结果里。`Output` 只捕获
  stdout——而且它会在命令失败时为你填充 `ExitError.Stderr`，那才是你真正想要的
  诊断信息。

**关键细节：** 有 `Start` 却没有配对的 `Wait` 会留下僵尸进程：子进程已退出，但
它的状态从未被回收。`Run`、`Output` 和 `CombinedOutput` 都会替你等待。

**另见：** process2（向它喂入 stdin）· process3（它的退出码）· cli1 ·
[本章](../README.md)

**参考资料**

- pkg.go.dev — os/exec: https://pkg.go.dev/os/exec
- Go 源码 — exec_test.go 的辅助进程模式: https://cs.opensource.google/go/go/+/master:src/os/exec/exec_test.go
