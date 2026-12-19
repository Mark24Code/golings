## httpsrv2 — ServeMux 的方法和路径模式

```go
mux.HandleFunc("GET /users/{id}", userHandler)

func userHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "user %s", r.PathValue("id"))
}
```

**为什么可行**

- 自 Go 1.22 起，`ServeMux` 模式可以携带方法和通配符。`GET /users/{id}` 只匹配该
  形状上的 GET，而 `r.PathValue("id")` 返回捕获到的路径段。

**底层原理**

- 匹配按**具体程度**而不是注册顺序进行：`/users/{id}` 胜过 `/users/`，带方法的
  模式胜过不带方法的。末尾斜杠仍然表示“子树”。两个重叠且没有一个更具体的模式会在
  注册时 panic——这是你在启动时就会发现的冲突。

**常见错误**

- 在 `http.DefaultServeMux` 上注册（通过 `http.HandleFunc`）。它是包级全局变量，
  任何被导入的包都可以往里添加——这正是 `net/http/pprof` 发布 `/debug/pprof/` 的
  方式（pprof3）。请构建你自己的 mux。

**关键细节：** 在 1.22 之前这需要一个第三方路由器，所以大多数 Go 教程仍然展示
一个。`{name...}` 捕获路径的剩余部分，`{$}` 锚定结尾——`"GET /{$}"` 只匹配 `/`。

**另见：** httpsrv1 · httpadv2（精确通配符名称）· pprof3 · logingest3 ·
[本章](../README.md)

**参考资料**

- pkg.go.dev — http.ServeMux：https://pkg.go.dev/net/http#ServeMux
- Go 博客 — Go 1.22 的路由增强：https://go.dev/blog/routing-enhancements
