## http1 — GET、关闭、读取

```go
func fetch(url string) (string, error) {
    resp, err := http.Get(url)
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return "", err
    }
    return string(body), nil
}
```

**为什么可行**

- `http.Get` 执行请求并返回一个响应，其 `Body` 是
  `io.ReadCloser`。读取它得到负载；关闭它把
  连接归还到池中。

**底层原理**

- `err != nil` 只覆盖**传输**失败——DNS、连接被拒、超时。404
  或 500 是*成功*的请求，所以必须单独检查 `resp.StatusCode`。
  这是 Go 中最常见的 HTTP bug。

**常见错误**

- 跳过 `defer resp.Body.Close()`，或者不排干就关闭。未关闭的
  body 会让它的连接永远无法回到池中；未读完就关闭的 body 无法
  复用。关闭前 `io.Copy(io.Discard, resp.Body)` 可以保持连接
  存活。

**关键细节：** `http.Get` 使用 `http.DefaultClient`，它**没有超时**——
一个接受连接却从不回应的服务器会让 goroutine 永远挂起。生产
代码构建一个共享的 `&http.Client{Timeout: …}` 并使用
`http.NewRequestWithContext`，让调用参与调用者的
取消。

**另见：** stdlib2（`io.ReadAll` 与 `io.Copy`）· context2（截止时间）·
httpsrv1（另一端）· testadv3（`httptest`）· [章节](../README.md)

**参考资料**

- pkg.go.dev — http.Client：https://pkg.go.dev/net/http#Client
- pkg.go.dev — net/http/httptest：https://pkg.go.dev/net/http/httptest
