## logingest8 — 在你自己的 mux 上使用 pprof，以及完成后的服务

```go
func WithPprof(mux *http.ServeMux) *http.ServeMux {
	mux.HandleFunc(PprofPrefix, pprof.Index)
	mux.HandleFunc(PprofPrefix+"cmdline", pprof.Cmdline)
	mux.HandleFunc(PprofPrefix+"profile", pprof.Profile)
	mux.HandleFunc(PprofPrefix+"symbol", pprof.Symbol)
	mux.HandleFunc(PprofPrefix+"trace", pprof.Trace)
	return mux
}

func NewService(store *Store, log *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", NewServer(store))
	WithPprof(mux)
	return WithLogging(mux, log)
}
```

**为什么可行**

- `net/http/pprof` 是围绕一个全局变量编写的。它的 `init()` 把处理器注册到 `http.DefaultServeMux` 上，这就是为什么通常的建议是一行空白导入——也是为什么该建议对你自行构建的 mux 毫无作用。
- 显式注册五个入口点，可以让你获得这些 profile，而不必接纳传递依赖挂在默认 mux 上的其他任何东西。`pprof.Index` 本身就能覆盖命名 profile（`heap`、`goroutine`、`allocs`、`block`、`mutex`、`threadcreate`），因此五次注册就是全部接口面。
- `ServeMux` 匹配的是**最长**的模式，而不是最先注册的模式。这正让 `mux.Handle("/", …)` 可以与 `"/debug/pprof/"` 共存而不会遮蔽它，也正因如此，两次注册的顺序无关紧要。
- 把日志中间件包在最外层，会让每个请求都经过日志器——包括拉取 profile 的请求，这在有人从生产机器上拉取 30 秒 CPU profile 时正是你想要的。

**关键细节：**你在生产代码中会看到的替代方案是 `mux.Handle("/debug/pprof/", http.DefaultServeMux)`，把整个默认 mux 转发到该前缀下。它更短且可行，但会暴露其他任何东西曾经注册到默认 mux 上的所有内容，使其可在 `/debug/pprof/` 下访问。显式注册只多几行，换来一个你确实可以枚举的接口面。

**关键细节：**这些端点不适合公开暴露。`/debug/pprof/cmdline` 会泄漏进程参数，`profile` 会乐于在每个请求中消耗 30 秒 CPU，而 goroutine dump 会详细描述你的内部结构。在真实部署中，它们应放在绑定到 localhost 或内部接口的独立监听器上——相同的处理器，不同的 `http.Server`。

**这就是 capstone。** 带哨兵错误的事件模型、并发安全的存储、方法模式路由、有界工作池、优雅停机、结构化日志、经模糊测试的解析器，以及运行时性能分析——由 `NewService` 组装成一个 `http.Handler`，第五阶段的 `Serve` 可以运行它，直到被告知停止。

**参考资料**

- pkg.go.dev — net/http/pprof: https://pkg.go.dev/net/http/pprof
- Go blog — Profiling Go Programs: https://go.dev/blog/pprof
- pkg.go.dev — http.ServeMux pattern precedence: https://pkg.go.dev/net/http#ServeMux
