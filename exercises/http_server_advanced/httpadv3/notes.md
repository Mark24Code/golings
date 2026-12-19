## httpadv3 — ReverseProxy.Rewrite

```go
&httputil.ReverseProxy{
    Rewrite: func(pr *httputil.ProxyRequest) {
        pr.SetURL(target) // 将出站请求指向后端
    },
}
```

**为什么可行**

- `Rewrite` 对每个被代理的请求运行，是出站请求获得目标地址的地方。
  没有 `SetURL`，出站 URL 永远不会被重新指定，所以代理不会转发到
  任何地方。

**底层原理**

- `Rewrite`（Go 1.20）出于安全原因取代了已废弃的 `Director`：
  `Director` 就地修改请求，所以入站的逐跳头和 `X-Forwarded-*` 头
  可能泄漏到后端 —— 客户端可以伪造 `X-Forwarded-For`。
  `ProxyRequest` 分离了 `In` 和 `Out`，而 `SetURL` 会剥离那些入站头
  并自行设置转发头。

**常见错误**

- 期望入站的 `Host` 被保留。它不会被保留，这是故意的 —— 当后端
  做虚拟主机时，设置 `pr.Out.Host = pr.In.Host`。

**关键细节：** `SetURL` 会**拼接路径**：目标为 `http://backend/api`
时，对 `/users` 的请求会被转发到 `/api/users`。而且代理两端都需要
超时，否则一个慢速后端就会占住你的 goroutine。

**另见：** httpadv1（头信任）· http1（客户端超时）· httpsrv4 ·
[本章](../README.md)

**参考资料**

- pkg.go.dev — httputil.ReverseProxy: https://pkg.go.dev/net/http/httputil#ReverseProxy ·
  ProxyRequest.SetURL: https://pkg.go.dev/net/http/httputil#ProxyRequest.SetURL
