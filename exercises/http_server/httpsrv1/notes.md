## httpsrv1 — 处理器与 httptest

```go
func greetHandler(w http.ResponseWriter, r *http.Request) {
    name := r.URL.Query().Get("name")
    if name == "" {
        name = "world"
    }
    fmt.Fprintf(w, "Hello, %s!", name)
}
```

**为什么可行**

- 处理器接收响应写入器和请求。`r.URL.Query()` 解析查询字符串，`Get` 对缺失的键
  返回 `""`——所以默认值就是一个简单的空字符串检查——而 `Fprintf` 写入 `w`，它是
  一个 `io.Writer`。

**底层原理**

- `http.HandlerFunc` 是一个**带有 `ServeHTTP` 方法的具名函数类型**，所以任何这种
  形状的函数都能转换成 `http.Handler`。这正是 `methods` 章节中“非结构体类型上的
  方法”在实际发挥作用。

**常见错误**

- 在写入之后设置头部。第一次 `Write` 会发送状态行和头部，所以之后的
  `w.Header().Set(...)` 会被静默忽略。顺序是：头部，然后 `WriteHeader`，然后响应体。

**关键细节：** 测试用 `httptest.NewRequest` 和 `NewRecorder` **直接**调用处理器
——没有网络、没有端口、没有服务器。这是测试处理器最快也最精确的方式；
`httptest.NewServer` 是用来测试*客户端*的。

**另见：** httpsrv2（路由）· httpsrv3（JSON）· testadv3 · http1（客户端一侧）·
[本章](../README.md)

**参考资料**

- pkg.go.dev — http.HandlerFunc：https://pkg.go.dev/net/http#HandlerFunc
- pkg.go.dev — httptest.NewRecorder：https://pkg.go.dev/net/http/httptest#NewRecorder
