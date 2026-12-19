## httpsrv4 — 中间件

```go
func withHeader(value string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            w.Header().Set("X-App", value)
            next.ServeHTTP(w, r) // 调用链继续
        })
    }
}
```

**为什么可行**

- 中间件就是 `func(http.Handler) http.Handler`：一个包装处理器并返回处理器的闭包。
  这个中间件设置一个头部，然后调用被包装的处理器，所以两者对每个请求都会运行。

**底层原理**

- 因为类型是标准的，来自互不相关来源的中间件可以组合：
  `logging(auth(recovery(mux)))`。它从外向内读取——最外层最先看到请求、最后看到
  响应，这就是为什么日志放在最外层，而恢复放在靠近处理器的位置。

**常见错误**

- 忘记 `next.ServeHTTP(w, r)`。调用链会静默停止：处理器从不运行，客户端收到一个
  空的 200。什么错误都不会报，这让第一次遇到的人要调试五分钟。

**关键细节：** 要记录或度量**状态码**，用一个记录 `WriteHeader` 收到什么的类型
包装 `http.ResponseWriter`——真正的写入器不会告诉你。这个记录器正是 `logingest6`
所构建的，也是它的中间件能够报告 `status=404` 的原因。

**另见：** httpsrv2 · anonymous_functions3（闭包）· slog2 ·
logingest6 · [本章](../README.md)

**参考资料**

- pkg.go.dev — http.Handler：https://pkg.go.dev/net/http#Handler
- Go 博客 — 编写 Web 应用：https://go.dev/doc/articles/wiki/
