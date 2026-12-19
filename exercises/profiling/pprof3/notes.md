## pprof3 — 自定义 mux 上的 pprof 端点

```go
import _ "net/http/pprof" // 在 http.DefaultServeMux 上注册处理器

mux := http.NewServeMux()
mux.HandleFunc("/healthz", healthz)
mux.Handle("/debug/pprof/", http.DefaultServeMux) // 转发该前缀
```

**为什么可行**

- 空白导入会把 `/debug/pprof/*` 注册到 `http.DefaultServeMux`。因此，
  运行**自己的** mux 的服务器一个端点都不会暴露，直到把该前缀转发给
  默认 mux。

**底层原理**

- 这也是安全方面的原因：依赖树中任意位置的包都可以空白导入
  `net/http/pprof`，随后任何使用默认 mux 的服务器都会提供堆转储和
  goroutine 栈。自己拥有 mux 意味着暴露必须是一条有意写下的代码 ——
  也就是这一行。

**常见错误**

- 注册 `"/debug/pprof"` 时漏掉末尾的斜杠。pprof 处理器位于该前缀之下
  （`/debug/pprof/heap`、`/goroutine` 等），而只有带末尾斜杠的模式才能
  匹配子树。

**关键细节：** 永远不要在公网监听端口上暴露它 —— 放到单独的内部端口，
或置于认证之后。配置好之后，一切都可以用 URL 访问：
CPU 用 `go tool pprof http://host/debug/pprof/profile?seconds=30`，内存用
`/heap`，所有栈用 `/goroutine?debug=2` —— 后者能发现泄漏。

**另见：** pprof1 · pprof2 · httpsrv2（为什么使用自己的 mux）· logingest8 ·
[本章](../README.md)

**参考资料**

- pkg.go.dev — net/http/pprof: https://pkg.go.dev/net/http/pprof
- Go — 诊断: https://go.dev/doc/diagnostics
