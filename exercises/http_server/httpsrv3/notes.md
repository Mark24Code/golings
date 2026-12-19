## httpsrv3 — JSON 进，JSON 出

```go
func echoHandler(w http.ResponseWriter, r *http.Request) {
    var req echoReq
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "bad request", http.StatusBadRequest)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    if err := json.NewEncoder(w).Encode(echoResp{Greeting: "Hello, " + req.Name + "!"}); err != nil {
        return
    }
}
```

**为什么可行**

- `r.Body` 是一个 `io.Reader`，`w` 是一个 `io.Writer`，所以解码器和编码器直接流式
  通过它们——没有中间缓冲区，也不需要 `io.ReadAll`。

**底层原理**

- `Encode` 会立即写入，这就是为什么必须在它**之前**设置 `Content-Type`。一旦写入
  第一个字节，头部就发送了，之后的任何修改都会被忽略——而且状态码已经是 200，所以
  响应中途的编码失败无法再变成 500。

**常见错误**

- 在 `http.Error` 之后忘记 `return`。它会写一个响应但不会停止处理器，所以执行会
  继续并写入第二个响应——日志中会出现 `superfluous response.WriteHeader call`。

**关键细节：** 加固解码端：`http.MaxBytesReader(w, r.Body, 1<<20)` 限制请求体，
这样客户端无法耗尽内存；`dec.DisallowUnknownFields()` 把拼错的字段变成错误，而不是
静默的零值。

**另见：** httpsrv1 · stdlib1（标签）· errors1 · logingest3 ·
[本章](../README.md)

**参考资料**

- pkg.go.dev — json.Decoder：https://pkg.go.dev/encoding/json#Decoder
- pkg.go.dev — http.MaxBytesReader：https://pkg.go.dev/net/http#MaxBytesReader
