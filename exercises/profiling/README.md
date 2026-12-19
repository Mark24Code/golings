# 性能分析

基准测试告诉你某件事*很慢*。性能分析（profile）告诉你**慢在哪里**。
Go 自带整套工具链：运行时中的采样分析器、`go tool
pprof` 查看器，以及一个能从运行中的进程暴露这两者的 HTTP 端点。

在这一切之前有一条规则：**先测量，不要猜测**。瓶颈几乎从不在你
觉得它应该在的地方，而没有 profile 就做的优化，结果好坏未知。

## 1. CPU 性能分析

```go
func captureCPUProfile(w io.Writer, work func()) error {
    if err := pprof.StartCPUProfile(w); err != nil {
        return err
    }
    defer pprof.StopCPUProfile()      // 刷新——并非可选
    work()
    return nil
}
```

`pprof1`。分析器每秒中断程序约 100 次，并记录每个 goroutine 的栈。
这些样本会先被缓冲，**只有在 `StopCPUProfile` 运行时才会写入 `w`**
—— 忘了它，你只会得到一个空文件且没有任何错误，这正是该练习所围绕的 bug。

启动后立即用 `defer` 调用它，理由和你 defer 其他所有清理操作一样。

实际上你很少手写这些：

```sh
go test -cpuprofile cpu.out -bench .
go tool pprof cpu.out            # 然后：top、list <func>、web
```

读 `top` 时要区分 **flat**（本函数内的时间）和 **cum**（包含其调用
在内的时间）。cum 高而 flat 低，说明开销在更下游。

## 2. 内存：`ReadMemStats` 与堆 profile

```go
var before, after runtime.MemStats
runtime.GC()
runtime.ReadMemStats(&before)

keep := alloc()

runtime.GC()
runtime.ReadMemStats(&after)
runtime.KeepAlive(keep)

return after.HeapAlloc - before.HeapAlloc
```

`pprof2`。两个调用让这项测量有意义，而两者都很容易被忽略：

- **每次读取前的 `runtime.GC()`**，这样之前已释放的垃圾不会被算作存活。
  没有它，你测量的是分配抖动，而不是驻留量。
- **`runtime.KeepAlive(keep)`**，这样编译器无法在第二次读取之前判定该值
  已死亡 —— 否则它会报告一个你仍然持有的对象驻留量为零。

`ReadMemStats` **会停止整个世界（STW）**，所以它是诊断手段，不应在
每个请求中调用。有用的字段：`HeapAlloc`（当前存活）、`TotalAlloc`（累计，
从不减少）、`Sys`（来自操作系统的内存）、`NumGC` 以及 `PauseTotalNs`。

如果要看分配*位置*而不是总量，请使用堆 profile ——
`go test -memprofile mem.out`，然后用 `go tool pprof -alloc_space`（所有
已分配）或 `-inuse_space`（采样时仍存活）。

## 3. 运行中服务器上的 `net/http/pprof`

```go
import _ "net/http/pprof"        // 副作用导入：注册到 DefaultServeMux

mux := http.NewServeMux()
mux.HandleFunc("/healthz", healthz)
mux.Handle("/debug/pprof/", http.DefaultServeMux)    // 转发该前缀
```

`pprof3`。该导入会把它的处理器注册到 `http.DefaultServeMux`。使用
**自己的** mux 的服务器因此不会暴露任何东西 —— 你必须显式转发该前缀，
这正是练习要修复的地方。

这也是安全上的要点：**仅凭空白导入就能发布调试端点**，所以依赖树中
任何导入它的包都会悄悄地给使用默认 mux 的服务器加上 `/debug/pprof/`。
永远不要把它暴露在公网监听端口上。把它放在单独的内部端口，或置于
认证之后。

配置好之后，一切都可以用 URL 访问：

```sh
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30   # CPU
go tool pprof http://localhost:6060/debug/pprof/heap                 # 堆
curl  http://localhost:6060/debug/pprof/goroutine?debug=2            # 所有栈
```

goroutine profile 是发现**泄漏**的利器：计数不断上升且从不回落，
所有栈都停在同一个通道发送上。

## 4. 其他 profile 以及工作流

| Profile | 回答的问题 |
|---|---|
| `profile`（CPU） | 时间花在哪里 |
| `heap` | 分配了什么，驻留了什么 |
| `goroutine` | 有多少个、阻塞在哪里 —— 泄漏检测 |
| `block` | goroutine 在同步原语上的等待位置（需要 `SetBlockProfileRate`） |
| `mutex` | 锁竞争（需要 `SetMutexProfileFraction`） |
| `allocs` | 自启动以来的分配位置 |
| `trace` | 调度器、GC 和系统调用时间线 —— `go tool trace` |

有效的循环是：**基准测试 → 性能分析 → 只改一处 → 再次基准测试**，
并用 `benchstat` 比较。并且先看那些低成本的收益 —— 循环内的分配、
热路径中的 `[]byte`→`string` 转换、遗漏的 `make([]T, 0, n)` —— 然后
再考虑任何更巧妙的做法。

## 常见陷阱

- **没有 `StopCPUProfile`，就没有 profile。** 静默输出空文件。
- **`ReadMemStats` 会停止整个世界**；不要在请求路径中调用它。
- **不先调用 `runtime.GC()`**，堆差值测的是垃圾，而不是驻留。
- **没有 `KeepAlive`**，编译器可能在你测量之前就释放该值。
- **导入 `net/http/pprof` 会发布端点**到默认 mux 上 ——
  永远不要放在公网端口。
- **CPU 性能分析有开销**（几个百分点）且是采样的：罕见但慢的
  路径可能完全看不到。
- **分析要基于真实的负载。** 缓存预热过的微基准测试告诉你的
  是关于缓存的事。

## 练习列表

- **pprof1** —— 用 defer 调用 `StopCPUProfile`，让 profile 被刷新。
- **pprof2** —— 在强制 GC 前后返回堆增长量。
- **pprof3** —— 将 `/debug/pprof/` 从自定义 mux 转发到默认 mux。

## 来源参考

- [Go 博客：Profiling Go Programs](https://go.dev/blog/pprof)
- [pkg.go.dev：runtime/pprof](https://pkg.go.dev/runtime/pprof) ·
  [net/http/pprof](https://pkg.go.dev/net/http/pprof) ·
  [runtime.MemStats](https://pkg.go.dev/runtime#MemStats)
- [诊断指南](https://go.dev/doc/diagnostics) —— 性能分析、追踪与
  调试集中在一处
- [go tool trace](https://pkg.go.dev/cmd/trace)

**下一篇：[applied](../applied/) →** —— 以真实代码的形态，同时涵盖
好几个章节。
