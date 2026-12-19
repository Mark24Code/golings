# 进程控制

shell 是一个运行其他程序（子进程）的程序，而 `os/exec` 加上 `os/signal` 就是所需
的全部机制。Go 的部分很小；其思想来自 Unix——子进程继承你的环境与文件描述符，
报告一个字节的退出状态，并且可能被一个它未必被允许捕获的信号中断。

贯穿本章的三个问题是：子进程*打印*了什么、*读取*了什么，以及它是如何*结束*的。

## 1. 运行子进程

```go
out, err := exec.Command(name, args...).Output()
```

`process1`。`exec.Command` 构建的是对一个进程的描述；在调用 `Run`、`Start`、
`Output` 或 `CombinedOutput` 之前什么都不会运行。`Output` 启动进程、收集 stdout、
等待其退出并返回字节——失败时还会填充 `ExitError.Stderr`，这正是你想要的诊断信息。

`Start` 给你一个正在运行的子进程，并把等待的工作交还给你。每个 `Start` 都需要一个
配对的 `Wait`，否则子进程会变成僵尸：已经退出，但状态从未被回收。

**测试如何获得子进程。** 它们重新运行测试二进制自身——
`os.Args[0]` 加上 `-test.run=^TestHelperProcess$` 和一个环境变量标记——
这正是 `os/exec` 自身测试套件使用的模式。不依赖 shell，不依赖 coreutils，
在所有平台上行为一致。

## 2. 标准输入与管道

```go
cmd.Stdin = strings.NewReader(input)
```

`process2`。给 `Stdin` 任何 `io.Reader`，`os/exec` 就会创建管道、把内容复制进去，
并且**在 reader 耗尽时关闭它**。那次关闭正是子进程在等待的 EOF；一个永远不关闭的
`StdinPipe` 是死锁，而不是错误。

```
   Filter():  strings.Reader ──► [pipe] ──► 子进程 stdin
                                            子进程 stdout ──► [pipe] ──► Output()
```

把两个子进程连在一起是同样的思路，也正是 shell 的 `|` 所做的事：

```go
b.Stdin, _ = a.StdoutPipe()
```

管道缓冲区是有限的（Linux 上约 64 KiB）。写入量超过这个值的子进程会阻塞，直到有人
把它排空，所以"先写完所有输入，再读取所有输出"在负载足够大时会死锁。`Output` 通过
并发排空避免了这个问题。

## 3. 退出状态

```go
var ee *exec.ExitError
if errors.As(err, &ee) {
    return ee.ExitCode(), nil   // 它运行了，并且失败了——这是一个结果
}
return -1, err                  // 它从未启动——这是一个错误
```

`process3`。这是两种不同的失败，混淆它们的代码就是一个无法区分"没有匹配"和
"grep 没有安装"的 shell。`*exec.ExitError` 恰好在一个进程被创建并以非零状态退出时
返回。

退出码是八位，0–255。被信号杀死的进程没有自己的退出码：shell 报告
`128 + signal`（SIGTERM 即 143），而 Go 的 `ExitCode()` 返回 **-1**，
细节在 `ProcessState` 中。

使用 `errors.As`，不要用类型断言——被包装的错误才是常态。

## 4. 信号

```go
ctx, stop := signal.NotifyContext(parent, syscall.SIGINT, syscall.SIGTERM)
defer stop()
<-ctx.Done()
```

`process4`。SIGTERM 的默认处置是立即终止进程——不执行 defer，不刷新缓冲区。
`signal.Notify`（`NotifyContext` 封装的就是它）会针对指定的信号替换这一行为，
把一个致命事件变成通道上的一个值。

```
   kill -TERM ──► 运行时处理函数 ──► 非阻塞发送 ──► 你的通道
                                          │
                                          └─ 没人准备好接收？信号被丢弃
```

因此有两条规则：**通道必须带缓冲**（一个槽位就够），并且 **`signal.Stop`** 最终
必须执行，否则进程会继续吞掉它已不再处理的信号。

SIGKILL 和 SIGSTOP 无法被捕获、阻塞或忽略——内核强制执行这一点。这就是为什么
监控程序先发 SIGTERM、只在宽限期之后才发 SIGKILL，也是为什么任何在退出途中必须
发生的事都要在 SIGTERM 时完成。

信号是 Unix 机制；Windows 没有 SIGTERM 可发，所以 `process4` 的子进程测试在那里
会跳过，而本章的其余部分在任何地方都能运行。

## 常见陷阱

- **每个 `Start` 都需要一个 `Wait`。** 否则：僵尸进程。
- **`Output` 只包含 stdout**；`CombinedOutput` 会合并 stderr。
- **未关闭的 stdin 管道是挂起**，不是错误。
- **不要对刷屏的子进程只在 `Wait` 之后读取 stdout**——管道会被填满，两个进程都会停下。
- **用 `errors.As(&ee)`**，绝不要用 `err.(*exec.ExitError)`。
- **被信号杀死的子进程 `ExitCode()` 为 -1**，而不是 `128+n`。
- **给信号通道加缓冲**，否则信号会被丢弃。
- **结束监听时调用 `signal.Stop`**。
- **绝不要用 `sh -c "… " + userInput` 构建命令**——那是 shell 注入。
  `exec.Command` 接收一个 argv 切片，正是为了让没有 shell 来解析它。

## 练习列表

- **process1** — 运行一个子进程并捕获它打印的内容。
- **process2** — 通过 stdin 给子进程喂入输入并读取它的回答。
- **process3** — 区分失败的命令与从未运行的命令。
- **process4** — 捕获 SIGTERM，而不是因它而死。

## 接下来去哪

byox 的 shell 课程有 76 个阶段，其中 19 个标记为*进程控制*、14 个标记为*终端 I/O*：
运行命令、接上 `|`、用 `>` 和 `2>` 重定向、把任务放到后台、把 Ctrl-C 转发给前台任务。
它们每一个都是本章加上一个解析器——而终端那部分（通过 `golang.org/x/term` 进入
原始模式）是 golings 故意留给它的内容。

## 参考资料

- [pkg.go.dev: os/exec](https://pkg.go.dev/os/exec) ·
  [exec.ExitError](https://pkg.go.dev/os/exec#ExitError) ·
  [os/signal](https://pkg.go.dev/os/signal)
- [Go 源码：exec_test.go](https://cs.opensource.google/go/go/+/master:src/os/exec/exec_test.go)
  — 这些练习使用的辅助进程模式
- [signal(7)](https://man7.org/linux/man-pages/man7/signal.7.html) — 信号处置，
  以及哪些信号无法被捕获

**入门阶段到此结束。** 三章、十二个练习，覆盖了语言路线图没有理由涉及、
但系统项目离开就无法启动的三个标准库领域。下一站是一个项目，而不是另一个练习：
[byox](https://github.com/madhank93/build-your-own-x)。
