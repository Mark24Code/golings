# CLI（flag）

Go 的 `flag` 包解析命令行标志，对大多数工具来说它已经足够——不需要
Cobra，也不需要 urfave/cli。它之所以值得一章，是因为一个远超标志本身
的结构性要点：使用 **`FlagSet`** 而不是包级函数，能把参数解析从无法
测试的全局状态变成可以用切片调用的普通函数。

## 1. 用 `FlagSet` 取代全局变量

```go
func parseGreeting(args []string) (string, int) {
    fs := flag.NewFlagSet("greet", flag.ContinueOnError)
    name := fs.String("name", "world", "who to greet")
    count := fs.Int("count", 1, "how many times")

    if err := fs.Parse(args); err != nil {
        return "", 0
    }
    return *name, *count
}
```

`cli1`。与 `flag.String(...)` + `flag.Parse()` 对比，后者注册到
`flag.CommandLine`——一个读取 `os.Args` 的包级全局变量。那种版本不能
调用两次（重复注册标志会 panic），不能被传入测试输入，还会污染其他
测试能看到的状态。

定义函数返回的是**指针**，因为值在 `Parse` 运行之前并不存在。
`fs.StringVar(&cfg.Name, "name", …)` 形式则绑定到结构体字段，对真实
工具来说通常更整洁。

错误行为在构造时选择：

| 模式 | 遇到错误标志时 |
|---|---|
| `flag.ContinueOnError` | `Parse` 返回错误——可测试的选择 |
| `flag.ExitOnError` | 打印用法并调用 `os.Exit(2)` |
| `flag.PanicOnError` | panic |

`ExitOnError` 正是某些 CLI 无法测试的原因：一个错误输入的测试会杀死
测试二进制。

## 2. 位置参数

```go
fs.Parse(args)
fs.Args()     // 标志之后的所有内容
fs.Arg(0)     // 没有时返回 "" —— 无需边界检查
fs.NArg()     // 有多少个
```

`cli2`。解析**在第一个非标志参数处停止**，这条规则让人意外：在
`["-v", "build", "./..."]` 中，`build` 结束了标志部分，所以它后面的
`-x` 是位置参数而不是标志。这是有意为之——正是它让
`go test -v ./... -run X` 能够工作——但这意味着除非分阶段解析，否则
标志必须放在位置参数之前。

`fs.Arg(0)` 返回 `""` 而不是 panic，这让"用户是否给了我子命令？"
的检查只需一行。

## 3. 子命令只是嵌套的 FlagSet

```go
switch fs.Arg(0) {
case "serve":
    serveFS := flag.NewFlagSet("serve", flag.ContinueOnError)
    port := serveFS.Int("port", 8080, "listen port")
    serveFS.Parse(fs.Args()[1:])       // 剩余部分，在子命令之后
    return serve(*port)
case "migrate":
    …
default:
    fs.Usage()
    return errUsage
}
```

`go`、`docker` 和 `kubectl` 就是这样组织的，标准库无需依赖就能覆盖
它。当你需要生成补全、深层嵌套和 man 手册时再用 Cobra——两个子命令
不需要。

## 4. `flag` 支持什么，不支持什么

支持：`-flag`、`--flag`、`-flag=value`、`-flag value`（用于非布尔值）、
`-help`/`-h`，以及通过 `flag.Value` 接口的自定义类型：

```go
type levels []string
func (l *levels) String() string     { return strings.Join(*l, ",") }
func (l *levels) Set(s string) error { *l = append(*l, s); return nil }

fs.Var(&lv, "level", "may be repeated")
```

不支持：单破折号合并（用 `-abc` 表示 `-a -b -c`）、必填标志，或互斥
集合。布尔值是唯一的语法陷阱——`-v true` *不* 起作用；要写 `-v` 或
`-v=true`，因为 `-v true` 会把 `true` 当成位置参数。

## 5. 让整个 CLI 可测试

与 `FlagSet` 相同的做法可以扩展到 `main`：

```go
func main() {
    if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}

func run(args []string, stdout, stderr io.Writer) error { … }
```

`main` 只负责接线和退出；`run` 接收它的参数和输出流（又是
`dependency_injection` 章节的做法）并返回错误。现在测试可以调用
`run([]string{"-name", "Go"}, &buf, io.Discard)` 并对缓冲区做断言——
整个工具都在测试之下，无需子进程。

退出码只应放在 `main` 中：`os.Exit` 会跳过所有被推迟的调用，所以在
逻辑内部调用它会丢失清理。

## 常见陷阱

- **`flag.Parse()` 使用全局变量和 `os.Args`** —— 无法测试。请使用
  `FlagSet`。
- **定义函数返回指针**；在 `Parse` 之后解引用。
- **解析在第一个位置参数处停止**，所以标志必须放在前面。
- **布尔标志需要 `-v` 或 `-v=true`**，绝不要写 `-v true`。
- **`ExitOnError` 会在错误输入时终止测试二进制**。
- **`os.Exit` 会跳过 defer** —— 只在 `main` 中调用它。
- **重复注册同名标志会 panic**，这就是使用全局标志的辅助函数不能
  被两个测试调用的原因。

## 练习列表

- **cli1** —— 在 `FlagSet` 上定义标志，解析显式切片，返回值。
- **cli2** —— 读取标志之后的第一个位置参数。

## 来源参考

- [pkg.go.dev：flag](https://pkg.go.dev/flag) ·
  [flag.Value](https://pkg.go.dev/flag#Value) ·
  [FlagSet.Args](https://pkg.go.dev/flag#FlagSet.Args)
- [Go by Example：命令行标志](https://gobyexample.com/command-line-flags) ·
  [子命令](https://gobyexample.com/command-line-subcommands)
- [Mat Ryer：我如何编写 HTTP 服务 / 可测试的 main](https://grafana.com/blog/2024/02/09/how-i-write-http-services-in-go-after-13-years/)

**构建应用层级的结尾。** 下一节：
[testing_advanced](../testing_advanced/) —— 让这一切保持诚实的工具。
