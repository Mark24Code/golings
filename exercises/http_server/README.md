# HTTP 服务器

Go 是为数不多的、标准库就能完整解决 HTTP 服务需求的少数语言之一。`net/http`
为你提供了生产级服务器、带方法和路径模式的路由器（自 Go 1.22 起），以及无需网络
就能测试处理器的测试包。框架是存在的；但大多数服务不需要框架。

这四个练习构成了一项服务的完整脊柱：处理器、路由、JSON 进出，以及中间件。

## 1. 处理器

```go
type Handler interface {
    ServeHTTP(w http.ResponseWriter, r *http.Request)
}

func greetHandler(w http.ResponseWriter, r *http.Request) {
    name := r.URL.Query().Get("name")
    if name == "" {
        name = "world"
    }
    fmt.Fprintf(w, "Hello, %s!", name)
}
```

`httpsrv1`。一个只有一个方法的接口——而 `http.HandlerFunc` 是一个带有 `ServeHTTP`
方法的*具名函数类型*，所以任何这种形状的函数都能转换成 `Handler`。这个技巧（在
函数类型上定义方法，来自 `methods` 章节）让你可以在任何地方写普通函数。

响应写入规则，按顺序：

1. 设置头部——`w.Header().Set(…)`——在**其他任何操作之前**。
2. 如果不是 200，调用一次 `w.WriteHeader(status)`。
3. 写响应体。

在第一次写入之后设置的头部会被静默丢弃，而第二次 `WriteHeader` 会记录
"superfluous response.WriteHeader call"。`http.Error(w, msg, code)` 用一次调用
完成错误场景的第 2 和第 3 步。

## 2. 用 `ServeMux` 路由

```go
mux := http.NewServeMux()
mux.HandleFunc("GET /users/{id}", userHandler)     // Go 1.22 模式
mux.HandleFunc("POST /users", createHandler)

id := r.PathValue("id")
```

`httpsrv2`。在 1.22 之前，`ServeMux` 只匹配前缀，每个项目都得为了 `GET /users/{id}`
引入一个路由器。现在模式是 `[METHOD ]/path/{wildcard}`，`r.PathValue` 读取路径段
，而 `{rest...}` 捕获路径的剩余部分。

优先级按**具体程度**，而不是注册顺序：`/users/{id}` 胜过 `/users/`，带方法的模式
胜过不带方法的。末尾斜杠仍表示“子树”，所以 `/static/` 匹配其下的所有内容。

使用你自己的 `*ServeMux`，而不是 `http.DefaultServeMux`——默认的是包级全局变量，
任何被导入的包都可以在上面注册，这正是 `net/http/pprof` 暴露你并不打算公开的调试
端点的方式（`pprof3`）。

## 3. JSON 进，JSON 出

```go
func echoHandler(w http.ResponseWriter, r *http.Request) {
    var req echoReq
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "bad request", http.StatusBadRequest)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    if err := json.NewEncoder(w).Encode(echoResp{Greeting: "Hello, " + req.Name + "!"}); err != nil {
        // 状态码已经发送；记录它，不要重写响应
        return
    }
}
```

`httpsrv3`。从 `r.Body`（一个读取器）解码，编码到 `w`（一个写入器）——双向流式
处理，没有中间缓冲区。在编码**之前**设置 `Content-Type`，因为 `Encode` 会立即
写入，之后头部就被冻结了。

两个加固习惯：用 `http.MaxBytesReader(w, r.Body, 1<<20)` 限制请求体大小，这样
客户端无法耗尽内存；当字段名拼错时应当报错而不是静默变成零值时，使用
`dec.DisallowUnknownFields()`。

## 4. 中间件

```go
func withHeader(value string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            w.Header().Set("X-App", value)
            next.ServeHTTP(w, r)          // 调用链在这里继续
        })
    }
}
```

`httpsrv4`。中间件就是 `func(http.Handler) http.Handler`——一个包装处理器并返回
处理器的闭包。因为类型是标准的，来自不同来源的中间件可以组合：

```ascii
request ──► logging ──► auth ──► recovery ──► mux ──► handler
                                                       │
response ◄── logging ◄── auth ◄── recovery ◄───────────┘
```

```mermaid
flowchart LR
  R["请求"] --> L["日志"] --> A["认证"] --> V["恢复"] --> M["mux"] --> H["处理器"]
  H -.response.-> V -.-> A -.-> L
```

顺序很重要，并且要从外向内读：`logging(auth(mux))` 记录所有内容，包括被拒绝的请求。
忘记调用 `next.ServeHTTP` 会静默吞掉请求——处理器从不运行，客户端收到一个空的 200。

要观察状态码（用于日志或指标），用一个记录 `WriteHeader` 被调用时参数的类型包装
`http.ResponseWriter`；这正是 `logingest7` 所构建的。

## 5. 实际运行一个服务

```go
srv := &http.Server{
    Addr:              ":8080",
    Handler:           mux,
    ReadHeaderTimeout: 5 * time.Second,     // 绝不要省略
    ReadTimeout:       15 * time.Second,
    WriteTimeout:      30 * time.Second,
    IdleTimeout:       60 * time.Second,
}
log.Fatal(srv.ListenAndServe())
```

`http.ListenAndServe(addr, mux)` 用于示例没问题，用于服务则是错误的：它**没有超时
**，所以一个 slow-loris 客户端可以让连接无限期保持打开。优雅关闭也属于这里——见下一
章。

每个处理器都在**各自的 goroutine** 中运行，所以它们共享的任何东西都需要 `sync`
章节的纪律。

## 常见陷阱

- **头部必须在第一次写入之前设置**；之后设置会被忽略。
- **两次 `WriteHeader`** 会记录多余调用警告，并保留第一次的状态。
- **`http.Error` 之后一定要 `return`**——它不会停止处理器。
- **`http.DefaultServeMux` 是全局的**；一个 import 就能在上面注册。
- **忘记 `next.ServeHTTP` 的中间件**会静默丢弃请求。
- **`ListenAndServe` 没有超时。** 请构建一个 `http.Server`。
- **处理器并发运行**——共享状态需要锁。
- **`r.Body` 是一条只能读一次的流**，应该由服务器关闭（处理器中不需要你关闭）。

## 练习列表

- **httpsrv1** — 写一个读取查询参数的处理器，用 `httptest` 测试。
- **httpsrv2** — 用 `"GET /users/{id}"` 路由，并读取路径值。
- **httpsrv3** — 解码 JSON 请求并编码 JSON 响应。
- **httpsrv4** — 写一个设置头部并调用下一个处理器的中间件。

## 来源参考

- [pkg.go.dev：net/http](https://pkg.go.dev/net/http) ·
  [ServeMux 模式](https://pkg.go.dev/net/http#ServeMux) ·
  [httptest](https://pkg.go.dev/net/http/httptest)
- [Go 博客：Go 1.22 的路由增强](https://go.dev/blog/routing-enhancements)
- [Go 博客：编写 Web 应用](https://go.dev/doc/articles/wiki/)
- [Cloudflare：Go net/http 超时完全指南](https://blog.cloudflare.com/the-complete-guide-to-golang-net-http-timeouts/)

**下一章：[http_server_advanced](../http_server_advanced/) →** — CSRF 防护、
精确通配符匹配，以及反向代理。
