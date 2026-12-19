## logingest6 — slog 中间件，以及读回你无法读取的状态码

```go
func NewLogger(w io.Writer, level slog.Level) *slog.Logger {
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level}))
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func WithLogging(next http.Handler, log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		log.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration", time.Since(start),
		)
	})
}
```

**为什么可行**

- `slog` 把*日志器（logger）*与*处理器（handler）*分离。处理器决定格式（这里是 JSON）、目标位置和最低级别；日志器只是你调用的 API。传入一个 `io.Writer` 而不是直接写 stderr，正是让整个东西可以用 `bytes.Buffer` 测试的原因。
- 中间件是一个从 `http.Handler` 到 `http.Handler` 的函数。因为第三阶段的 `Server` 已经是一个 `http.Handler`，它可以不经修改地被包装——服务并不知道自己正在被记录日志。
- 在 `next.ServeHTTP` 返回*之后*记录日志，是每个请求一条记录成为可能的原因，也是状态码和耗时同时可知的唯一时机。

**关键细节：**`http.ResponseWriter` 是只写的。它没有 `Status()` 方法，因此想要状态码的中间件必须拦截它——把真正的 `ResponseWriter` 嵌入结构体并遮蔽 `WriteHeader`。嵌入很重要：记录器免费继承 `Write` 和 `Header`，并且仍然是一个有效的 `ResponseWriter`，因此你只需要覆盖你关心的那一个方法。

**关键细节：**记录器初始化为 `http.StatusOK`，而不是零值。处理器可能写入响应体而从未调用 `WriteHeader`——此时 `net/http` 会隐式发送 200，而初始化为 0 的记录器会记录 `"status": 0`，一个根本不存在的状态码。基于该字段构建的每个仪表盘都会对服务中最常见的响应悄悄地出错。

**关键细节：**`WriteHeader` 必须既记录又转发。只保存状态码的覆盖实现可以编译、日志也完全正确，却从不发送响应头——无论处理器要求什么状态码，客户端都会收到 200。这个 bug 在日志中不可见，因此测试既断言 `rec.Code`（客户端看到的内容），也断言日志记录。

**参考资料**

- pkg.go.dev — log/slog: https://pkg.go.dev/log/slog
- Go blog — Structured Logging with slog: https://go.dev/blog/slog
- pkg.go.dev — http.ResponseWriter: https://pkg.go.dev/net/http#ResponseWriter
