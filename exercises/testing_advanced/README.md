# 高级测试

[testing](../testing/) 章节介绍了基础内容：`_test.go` 文件中的
`TestXxx(*testing.T)`、用于失败并继续的 `t.Errorf`、用于失败并停止的
`t.Fatalf`。本章介绍工具包的其余部分 —— 将测试套件与一堆测试区分开来的
四件事。

## 1. 表驱动测试与子测试

```go
cases := []struct {
    name string
    in   int
    want string
}{
    {"multiple of three", 3, "Fizz"},
    {"multiple of five", 5, "Buzz"},
    {"multiple of fifteen", 15, "FizzBuzz"},
    {"plain number", 7, "7"},
}

for _, tc := range cases {
    t.Run(tc.name, func(t *testing.T) {
        if got := fizzbuzz(tc.in); got != tc.want {
            t.Errorf("fizzbuzz(%d) = %q, want %q", tc.in, got, tc.want)
        }
    })
}
```

`testadv1`。这是 Go 测试的*那个*惯用模式。添加一个用例只需一行，每个子测试
独立报告，而 `go test -run 'TestFizzBuzz/multiple_of_five'` 只运行指定的
一个。

`name` 字段不是装饰 —— 没有 `t.Run` 时，失败只会说“测试失败”，你得自己去
翻找；有了它，失败的用例会自报家门。好的失败消息还要包含**输入、实际结果和
期望结果**，按此顺序，这样仅凭消息就足以采取行动。

在子测试中使用 `t.Parallel()` 可以并发运行各用例。从 Go 1.22 起，循环变量是
每次迭代独立的，因此不再需要旧的 `tc := tc` 那一行。

## 2. 模糊测试

```go
func FuzzReverse(f *testing.F) {
    for _, seed := range []string{"hello", "", "abc", "Hello, 世界"} {
        f.Add(seed)
    }
    f.Fuzz(func(t *testing.T, s string) {
        rev := reverse(reverse(s))
        if rev != s {
            t.Errorf("round trip: got %q, want %q", rev, s)
        }
        if !utf8.ValidString(reverse(s)) {
            t.Errorf("reverse produced invalid UTF-8")
        }
    })
}
```

`testadv2`。模糊测试陈述了一条对*每个*输入都必须成立的**性质**，工具链生成
输入试图打破它。种子语料库（`f.Add`）在普通的 `go test` 期间也会运行；
`go test -fuzz=FuzzReverse` 则开始生成输入。

上面两条性质是经典组合：必须返回原值的往返性质，以及按字节反转的实现会在
`"Hello, 世界"` 上违反的不变量（仍是有效的 UTF-8）—— 这正是本练习围绕的
缺陷。

当模糊测试发现失败时，会把该输入写入 `testdata/fuzz/…`，它会成为永久的
回归测试。模糊测试适合解析器、编码器、规范化器 —— 任何处理不可信输入的场景。

## 3. 测试 HTTP 处理器

```go
req := httptest.NewRequest(http.MethodGet, "/ping", nil)
rec := httptest.NewRecorder()

pingHandler(rec, req)

res := rec.Result()
if res.StatusCode != http.StatusOK { … }
body, _ := io.ReadAll(res.Body)
```

`testadv3`。`httptest.NewRequest` 无需网络即可构造请求；`NewRecorder` 捕获
处理器写入的内容。直接调用处理器比启动服务器更快，并且恰好测试你想测的单元。

与之相对的是 `httptest.NewServer`，它在回环端口上启动一个**真实**服务器 ——
当测试*客户端*（`http1`）时它是正确的工具，因为它会经过真实的请求序列化。

## 4. 基准测试

```go
func BenchmarkSumSlice(b *testing.B) {
    data := make([]int, 1000)
    for i := range data {
        data[i] = i
    }
    for b.Loop() {          // Go 1.24+ 写法
        sumSlice(data)
    }
}
```

`testadv4`。用 `go test -bench=. -benchmem` 运行。`b.Loop()`（Go 1.24）
取代了 `for i := 0; i < b.N; i++`，并修复了两个长期存在的问题：循环前的
准备工作自动不计入计时，无需 `b.ResetTimer()`；编译器也无法优化掉调用，
因此不再需要用旧的 `result = …` 接收变量。

把输出读作 ns/op、B/op、allocs/op —— 并用 `benchstat` 比较多次运行的结果，
因为单个数字只是噪声。

## 5. 值得了解的辅助函数

| 调用 | 作用 |
|---|---|
| `t.Helper()` | 失败位置指向调用方，而非辅助函数 |
| `t.Cleanup(fn)` | 测试结束后运行，包括子测试 —— 比 `defer` 更好 |
| `t.TempDir()` | 临时目录，自动删除 |
| `t.Setenv(k, v)` | 测试后恢复环境变量（会禁用并行） |
| `t.Skip()` / `testing.Short()` | 在 `-short` 时跳过慢速测试 |
| `TestMain(m)` | 为整个包进行一次性的初始化/清理 |

Go 有意不提供两样东西：断言库（标准惯用法是
`if got != want { t.Errorf(...) }`）和 mock 框架（`mock1`）。两者都是
设计选择，而非遗漏。

并发代码务必用 `-race` 运行（`mise run test` 会这样做），并注意
`go test` 会缓存结果 —— 一个“没运行”却通过的测试是被缓存了；用 `-count=1`
强制重新运行。

## 常见陷阱

- **在非测试 goroutine 中调用 `t.Fatal` 不会生效** —— 它会在错误的
  goroutine 上调用 `runtime.Goexit`。请通过通道把失败传回来。
- **缺少 `t.Helper()`** 会让每个失败都指向你的断言辅助函数。
- **`t.Parallel()` 子测试在父测试返回之后才运行**，因此父测试中 defer 的内容
  已经执行了 —— 请使用 `t.Cleanup`。
- **模糊测试目标必须是确定性的**；其中的随机性会让失败无法复现。
- **`-race` 大致会让运行时间翻倍**，但在 CI 中仍然值得。
- **不使用 `b.Loop` 的基准测试**需要在准备工作之后调用 `b.ResetTimer()`。
- **测试缓存**可能掩盖不稳定问题；有疑问时用 `-count=1`。

## 练习列表

- **testadv1** —— 对照 `t.Run` 子测试表实现 FizzBuzz。
- **testadv2** —— 修复按字节反转的函数，使模糊测试性质在多字节输入上成立。
- **testadv3** —— 编写一个处理器，并用 `httptest` 对其断言。
- **testadv4** —— 实现 `b.Loop()` 基准测试所测量的函数。

## 来源参考

- [Go 博客：使用子测试和子基准测试](https://go.dev/blog/subtests) ·
  [模糊测试教程](https://go.dev/doc/tutorial/fuzz) ·
  [可测试的示例](https://go.dev/blog/examples)
- [pkg.go.dev: testing](https://pkg.go.dev/testing) ·
  [testing.B.Loop](https://pkg.go.dev/testing#B.Loop) ·
  [net/http/httptest](https://pkg.go.dev/net/http/httptest)
- [Go Wiki: TableDrivenTests](https://go.dev/wiki/TableDrivenTests)
- [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat)

**下一章：[profiling](../profiling/) →** —— 当基准测试表明它很慢，而你
需要知道原因时。
