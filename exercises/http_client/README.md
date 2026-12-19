# HTTP 客户端

`net/http` 是标准库中生产级的 HTTP 客户端——包含连接池、keep-alive、
HTTP/2、重定向和代理支持。一个练习涵盖了基本形态；本章涵盖服务在
此之外还需要什么。

## 1. 基本请求

```go
resp, err := http.Get(url)
if err != nil {
    return "", err
}
defer resp.Body.Close()          // 始终如此

body, err := io.ReadAll(resp.Body)
```

`http1`。这里有三个关键点：

- **`err != nil` 只覆盖传输失败** —— DNS、连接被拒绝、
  超时。404 或 500 是*成功*的请求；你必须自己检查
  `resp.StatusCode`。这是 Go 中最常见的 HTTP bug。
- **始终关闭 body**，即使你不读取它。未关闭的 body
  会让它的连接永远无法回到连接池——这种泄漏看起来像
  “服务最终停止发请求了”。
- **关闭前先排干**，如果你想复用连接：
  `io.Copy(io.Discard, resp.Body)`。未读完就关闭的 body 无法保持连接存活。

## 2. 不要在生产环境使用 `http.DefaultClient`

`http.Get` 使用 `http.DefaultClient`，它**没有超时**。一个服务器
接受你的连接却从不回应，会让那个 goroutine 永远挂起。

```go
var client = &http.Client{
    Timeout: 10 * time.Second,     // 整个请求：拨号 + 写入 + 读取 body
}
```

构建一个客户端并**共享它**——`http.Client` 可安全并发使用，
它的 transport 正是连接池所在。每个请求创建一个客户端
会扔掉连接池，而在循环中会耗尽文件描述符。

当调优很重要时，旋钮在 transport 上：

```go
&http.Transport{
    MaxIdleConnsPerHost: 100,      // 默认 2 — 往往是真正的瓶颈
    IdleConnTimeout:     90 * time.Second,
}
```

## 3. 对真实工作而言，context 胜过 `Timeout`

`Client.Timeout` 是一个生硬的逐请求上限。用 context 构建的请求
参与调用者的取消，因此被放弃的 HTTP handler 会拆除
它正在等待的上游调用：

```go
req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
if err != nil {
    return err
}
resp, err := client.Do(req)
```

这是应当默认采用的形式。`errors.Is(err, context.DeadlineExceeded)`
区分“我们超时了”与“服务器拒绝了”。

## 4. 发送和接收 JSON

```go
buf, _ := json.Marshal(payload)
req, _ := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(buf))
req.Header.Set("Content-Type", "application/json")

resp, err := client.Do(req)
…
defer resp.Body.Close()
if resp.StatusCode != http.StatusOK {
    return fmt.Errorf("upstream returned %s", resp.Status)
}
var out Response
if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
    return err
}
```

`json.NewDecoder(resp.Body).Decode` 是流式的；`io.ReadAll` 再 `json.Unmarshal`
会先把整个响应缓冲下来。优先使用解码器，并用 `io.LimitReader` 或
`http.MaxBytesReader` 限制不可信响应的大小。

## 5. 不联网的测试

```go
srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    io.WriteString(w, "pong")
}))
defer srv.Close()

body, err := fetch(srv.URL)
```

这正是 `http1` 的测试所做的，也是正确的模式：一个监听真实回环端口的
**真实**服务器，所以你发出的请求就是被解析的那个请求。用接口伪造
`http.Client` 测试的是你的 mock，而不是你的 HTTP。

对可测试代码的推论：把 URL（最好还有 `*http.Client`）作为
参数传入，而不是写死为常量——这就是 `dependency_injection`
章节的应用。

## 常见陷阱

- **`http.DefaultClient` 没有超时。** 请设置一个。
- **`err == nil` 不意味着成功。** 检查 `resp.StatusCode`。
- **始终 `defer resp.Body.Close()`**，并排干 body 如果你想让连接
  回来。
- **复用一个客户端**；不要每次调用都构造一个。
- **`MaxIdleConnsPerHost` 默认为 2**，会把高并发客户端
  限制成不断重连。
- **对不可信响应调用 `io.ReadAll`** 是无界内存。
- **请求体是一个 `io.Reader`，只能读取一次**——重试需要
  `bytes.NewReader`，而不是已被消费的流。
- **只重试幂等请求**，并且只带退避和上限。

## 练习列表

- **http1** — 对一个 `httptest` 服务器 GET 一个 URL，关闭 body，
  并读取响应。

## 来源参考

- [pkg.go.dev：net/http](https://pkg.go.dev/net/http) ·
  [http.Client](https://pkg.go.dev/net/http#Client) ·
  [http.Transport](https://pkg.go.dev/net/http#Transport)
- [pkg.go.dev：net/http/httptest](https://pkg.go.dev/net/http/httptest)
- [Go 博客：Context](https://go.dev/blog/context) — 跨请求边界的
  取消

**标准库与 I/O 层级的结尾。** 下一章：[http_server](../http_server/)——
同一条连接的另一端。
