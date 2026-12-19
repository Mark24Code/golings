## process2 — 写入子进程的 stdin

```go
cmd := exec.Command(name, args...)
cmd.Stdin = strings.NewReader(input)
out, err := cmd.Output()
```

**为什么可行**

- 把 `Stdin` 设为任何 `io.Reader`，`os/exec` 就会完成管道连接：它创建管道，在一个
  goroutine 中把 reader 复制进去，并且——这是最重要的部分——**在 reader 耗尽时关闭
  管道**。那次关闭正是子进程在等待的 EOF。

**底层原理**

- 这是 shell 管道的一半。`a | b` 是两个进程，其中 `b` 的 stdin 接到 `a` 的 stdout；
  在 Go 中就是 `b.Stdin, _ = a.StdoutPipe()`，而 byox 的 shell 课程很大程度上就是
  这个思想加上作业控制。

**常见错误**

- 使用 `StdinPipe` 却从不关闭它。子进程一直读到 EOF，而 EOF 永远不会到来，于是两个
  进程互相等待——这种死锁看起来像挂起，而不是失败。使用 `cmd.Stdin = reader` 时
  关闭是自动的。

**关键细节：** 写入量超过管道缓冲区（Linux 上约 64 KiB）的子进程会阻塞，直到有人
把它排空。喂入大量 stdin*并且*只在 `Wait` 之后才读取 stdout，你就会死锁；`Output`
通过并发排空避免了这个问题。

**另见：** process1（捕获 stdout）· files2（`bufio.Scanner`）· di1 ·
[本章](../README.md)

**参考资料**

- pkg.go.dev — exec.Cmd.Stdin: https://pkg.go.dev/os/exec#Cmd
- pkg.go.dev — exec.Cmd.StdinPipe: https://pkg.go.dev/os/exec#Cmd.StdinPipe
