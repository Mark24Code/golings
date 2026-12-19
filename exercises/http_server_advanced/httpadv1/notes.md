## httpadv1 — CrossOriginProtection

```go
func protect(h http.Handler) http.Handler {
    return http.NewCrossOriginProtection().Handler(h)
}
```

**为什么可行**

- `http.CrossOriginProtection`（Go 1.25）包装处理器，并拒绝来源为跨站的
  **不安全方法** —— POST、PUT、DELETE、PATCH。裸处理器会接受它们，
  这正是测试要捕获的。

**底层原理**

- 该检查读取浏览器的 **`Sec-Fetch-Site`** 头，它描述请求来自何处。
  这意味着 CSRF 防御无需令牌、无需会话存储，也无需为每个表单接线。
  安全方法（GET、HEAD、OPTIONS）原样通过 —— 会改变状态的 GET 才是
  真正的 bug。

**常见错误**

- 把它当作认证。它依赖于真实浏览器发送真实的元数据；任何自行设置
  请求头的客户端都不受影响。它防御的是恶意的*页面*，这正是 CSRF 的
  定义，仅此而已。

**关键细节：** 例外需要显式配置 —— `AddTrustedOrigin` 用于已知的合作方
站点，`AddInsecureBypassPattern` 用于非浏览器客户端调用的端点（webhook）。
只包装整个 mux 一次，而不是每个处理器各包一次。

**另见：** httpsrv4（中间件形态）· httpadv3（代理头处理）·
[本章](../README.md)

**参考资料**

- pkg.go.dev — http.CrossOriginProtection: https://pkg.go.dev/net/http#CrossOriginProtection
- MDN — Sec-Fetch-Site: https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers/Sec-Fetch-Site
