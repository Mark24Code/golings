## process3 — "它失败了"和"它从未运行"是两回事

```go
err := exec.Command(name, args...).Run()
if err == nil {
    return 0, nil
}
var ee *exec.ExitError
if errors.As(err, &ee) {
    return ee.ExitCode(), nil   // 运行了，并以非零状态退出
}
return -1, err                  // 从未启动
```

**为什么可行**

- `*exec.ExitError` **恰好在子进程运行并以非零状态退出时**返回。任何其他错误——
  不在 `PATH` 上、不可执行、工作目录无效——都意味着从未创建进程。把两者混为一谈，
  就会得到一个无法区分"没有匹配"和"grep 没有安装"的 shell。

**底层原理**

- 退出码是八位，0–255。被信号杀死的进程没有自己的退出码；Unix shell 报告
  `128 + signal`，而 Go 的 `ExitCode()` 在这种情况下返回 **-1**。
  `ee.ProcessState` 携带具体细节。

**常见错误**

- 使用 `err.(*exec.ExitError)` 而不是 `errors.As`。一旦有任何东西用 `%w` 包装了
  错误，直接类型断言就会失败，而包装是常态。

**关键细节：** `exec.LookPath` 自己执行 `PATH` 查找并返回 `exec.ErrNotFound`——
当你想在开始任何工作之前就失败，而不是等到 `Run` 那一刻时，这很有用。

**另见：** process1（运行它）· errors3（`errors.Is`/`As`）·
[本章](../README.md)

**参考资料**

- pkg.go.dev — exec.ExitError: https://pkg.go.dev/os/exec#ExitError
- pkg.go.dev — os.ProcessState.ExitCode: https://pkg.go.dev/os#ProcessState.ExitCode
