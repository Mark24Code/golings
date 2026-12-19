## testadv3 — 使用 httptest 测试处理器

```go
func pingHandler(w http.ResponseWriter, r *http.Request) {
    if _, err := w.Write([]byte("pong")); err != nil {
        return
    }
}
```

**为什么可行**

- `httptest.NewRequest` 构造请求，不涉及网络；`NewRecorder` 捕获处理器写入的
  状态码、响应头和响应体。测试直接调用处理器并对记录器进行断言。

**底层原理**

- `w.Write` 在写入第一个字节时会隐式发送 `200 OK`，这就是处理器不需要显式
  调用 `WriteHeader` 的原因。这也意味着在首次写入之后设置的响应头会被忽略 ——
  即 httpsrv1 中的顺序规则。

**常见错误**

- 在处理器测试中使用 `httptest.NewServer`。那会在回环端口上启动真实服务器 ——
  它是测试**客户端**（http1）的正确工具，而当被测单元就是处理器本身时，
  这是不必要的开销。

**关键细节：**`w.Write` 返回 `(int, error)`，忽略它会触发本仓库 lint 步骤中的
`errcheck`。在处理器中，该错误通常表示客户端已断开 —— 没有对象可以发送错误
响应，因此直接返回就是正确的处理方式。

**另见：**httpsrv1（编写处理器）· http1（客户端）· testadv1 ·
logingest7 · [本章](../README.md)

**参考资料**

- pkg.go.dev — httptest.NewRecorder：https://pkg.go.dev/net/http/httptest#NewRecorder
- pkg.go.dev — httptest.NewRequest：https://pkg.go.dev/net/http/httptest#NewRequest
