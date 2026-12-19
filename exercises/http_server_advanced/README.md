# HTTP 服务器 —— 进阶

真实服务需要、而基础章节遗漏的三件事：防御跨站请求、精确处理路径通配符，
以及代理到后端。这三者都在 `net/http` 及其 `httputil` 子包中 ——
依然不需要框架。

## 1. 无需令牌的 CSRF 防护（`http.CrossOriginProtection`，Go 1.25）

```go
func protect(h http.Handler) http.Handler {
    return http.NewCrossOriginProtection().Handler(h)
}
```

`httpadv1`。经典的 CSRF 防御意味着生成令牌、存入会话、嵌入每个表单，
并在提交时比较。Go 1.25 提供了更简单的机制：浏览器现在会发送
**`Sec-Fetch-Site`** 描述请求的来源，而 `CrossOriginProtection` 会拒绝
来源为跨站的**不安全方法**（POST、PUT、DELETE、PATCH）。

安全方法 —— GET、HEAD、OPTIONS —— 会原样通过，这是正确的：
它们本就不应改变状态，会改变状态的 GET 才是真正的 bug。

显式配置例外：

```go
p := http.NewCrossOriginProtection()
p.AddTrustedOrigin("https://admin.example.com")   // 允许已知的合作方
p.AddInsecureBypassPattern("/api/webhook")        // 非浏览器调用方
```

需要理解的局限：这依赖于**浏览器**发送真实可信的
`Sec-Fetch-Site` 元数据。它防御的是真实浏览器中的恶意页面 ——
这正是 CSRF —— 对于自行设置请求头的客户端则毫无作用，那正是
认证要解决的问题。

## 2. 通配符必须按名称匹配

```go
mux.HandleFunc("GET /users/{id}/posts/{postID}", func(w http.ResponseWriter, r *http.Request) {
    postID := r.PathValue("postID")     // 完全一致的通配符名称
})
```

`httpadv2`。`r.PathValue` 按**模式中写明的名字**查找通配符。
模式写的是 `{postID}`，你却请求 `"post_id"`，得到的会是
`""` —— 没有错误，没有 panic，只是一个空字符串流入你的处理器。

值得了解的规则：

- 名称区分大小写，必须完全匹配。
- `{name}` 恰好匹配一个路径段；`{name...}`（在末尾）匹配路径的剩余部分，
  包括斜杠。
- 末尾的 `{$}` 用于锚定：`"GET /{$}"` 只匹配 `/`，而不是所有路径。
- 同一模式中重复的通配符名称会在**注册时 panic**，这是这里唯一会
  大声失败的错误。

由于拼写错误是静默的，所以要验证：把空的 `PathValue` 当作 400 处理，
而不是把它传往下游。

## 3. 使用 `Rewrite` 进行反向代理

```go
proxy := &httputil.ReverseProxy{
    Rewrite: func(pr *httputil.ProxyRequest) {
        pr.SetURL(target)          // 将出站请求指向后端
        pr.Out.Host = pr.In.Host   // 可选：保留入站 Host
    },
}
```

`httpadv3`。`ReverseProxy` 把请求复制到后端，并把响应流式传回。
`Rewrite` 钩子（Go 1.20）取代了更旧的 `Director` 字段，原因是一个
值得了解的安全问题：

`Director` 就地修改请求，所以**入站的逐跳头和转发头可能泄漏**到
后端 —— 客户端可以伪造 `X-Forwarded-For`。`Rewrite` 接收带有独立
`In` 和 `Out` 请求的 `ProxyRequest`，而 `SetURL` 会剥离入站的转发头并
自行设置 `X-Forwarded-For`。相同的代码形态，更安全的默认值。

`SetURL` 还会**拼接路径**：目标为 `http://backend/api` 时，对
`/users` 的请求会发往 `/api/users`。而且 `pr.Out.Host` 默认故意*不*
保留 —— 当后端做虚拟主机时再显式设置它。

## 4. 优雅关闭，因为真实服务器需要它

```go
srv := &http.Server{Addr: ":8080", Handler: mux, ReadHeaderTimeout: 5 * time.Second}

go func() {
    if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
        log.Fatal(err)
    }
}()

<-ctx.Done()                        // 通过 signal.NotifyContext 响应 SIGINT/SIGTERM

shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
if err := srv.Shutdown(shutdownCtx); err != nil {
    log.Printf("forced shutdown: %v", err)
}
```

`Shutdown` 停止接受新连接，并等待进行中的处理器完成，最多等到截止时间。
两个细节：`ListenAndServe` 在干净关闭时返回 `http.ErrServerClosed`，
所以那不是需要报告的错误；而 `Shutdown` **不会**等待被劫持的连接或
WebSocket 连接 —— 那些需要你自己跟踪。综合项目（`logingest6`）
正是这样构建的。

## 常见陷阱

- **用错误的名称调用 `PathValue` 会静默返回 `""`**。
- **重复的通配符名称**在注册时 panic。
- **`CrossOriginProtection` 信任浏览器元数据** —— 不能替代认证。
- **`Director` 已废弃**；使用 `Rewrite` 以避免头信息泄漏。
- **`SetURL` 会拼接路径** —— 带路径的目标会给每条路由加上前缀。
- **`Shutdown` 之后的 `http.ErrServerClosed` 是成功**，不是失败。
- **代理两端都需要超时**，否则慢速后端会一直占住你的 goroutine。

## 练习列表

- **httpadv1** —— 用 `CrossOriginProtection` 包装处理器，使跨站 POST
  被阻止。
- **httpadv2** —— 用完全一致的通配符名称读取路径值。
- **httpadv3** —— 用 `pr.SetURL` 将代理指向其后端。

## 来源参考

- [pkg.go.dev：http.CrossOriginProtection](https://pkg.go.dev/net/http#CrossOriginProtection)
  （Go 1.25）
- [pkg.go.dev：ServeMux 模式](https://pkg.go.dev/net/http#ServeMux) ·
  [Request.PathValue](https://pkg.go.dev/net/http#Request.PathValue)
- [pkg.go.dev：httputil.ReverseProxy](https://pkg.go.dev/net/http/httputil#ReverseProxy) ·
  [ProxyRequest.SetURL](https://pkg.go.dev/net/http/httputil#ProxyRequest.SetURL)
- [pkg.go.dev：Server.Shutdown](https://pkg.go.dev/net/http#Server.Shutdown)
- [MDN：Sec-Fetch-Site](https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers/Sec-Fetch-Site)

**下一篇：[cli](../cli/) →** —— 另一种程序，以及让它可测试的 flag
解析。
