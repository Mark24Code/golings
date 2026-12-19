## httpadv2 — PathValue 接受完全一致的通配符名称

```go
mux.HandleFunc("GET /users/{id}/posts/{postID}", func(w http.ResponseWriter, r *http.Request) {
    postID := r.PathValue("postID") // 与模式完全匹配
    ...
})
```

**为什么可行**

- `r.PathValue` 按**模式中写明的名称**查找通配符。模式写的是 `{postID}`，
  所以 `PathValue("post_id")` 什么也找不到。

**底层原理**

- 找不到时返回 `""` —— 没有错误，没有 panic。空字符串随后流入处理器，
  就好像客户端发来了它一样，这就是为什么这里的拼写错误会产生一个
  令人困惑的 200 和空响应体，而不是失败。

**常见错误**

- 以为 snake_case 能用，因为 URL 看起来像那样。通配符名称是模式中
  区分大小写的标识符，仅此而已；路径段的内容与名称无关。

**关键细节：** `{name}` 恰好匹配一个路径段，`{name...}`（在末尾）匹配
路径剩余部分，包括斜杠，而 `{$}` 锚定末尾。在同一模式中注册
**两次相同的通配符名称**会 panic —— 这是该领域唯一会大声失败的错误。
把空的 `PathValue` 当作 400 处理，而不是传下去。

**另见：** httpsrv2（路由基础）· httpsrv3（验证输入）·
logingest3 · [本章](../README.md)

**参考资料**

- pkg.go.dev — Request.PathValue: https://pkg.go.dev/net/http#Request.PathValue
- pkg.go.dev — ServeMux 模式: https://pkg.go.dev/net/http#ServeMux
