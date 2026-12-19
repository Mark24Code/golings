## logingest3 — 使用 Go 1.22 方法模式进行路由

```go
func NewServer(store *Store) *Server {
	s := &Server{store: store, mux: http.NewServeMux()}
	s.mux.HandleFunc("POST /events", s.handleIngest)
	s.mux.HandleFunc("GET /events/{source}", s.handleBySource)
	return s
}

func (s *Server) handleIngest(w http.ResponseWriter, r *http.Request) {
	var e Event
	if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
		http.Error(w, "malformed JSON body", http.StatusBadRequest)
		return
	}
	if err := s.store.Add(e); err != nil {
		if errors.Is(err, ErrInvalidEvent) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, "could not store event", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (s *Server) handleBySource(w http.ResponseWriter, r *http.Request) {
	events := s.store.BySource(r.PathValue("source"))
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(events); err != nil {
		http.Error(w, "could not encode events", http.StatusInternalServerError)
	}
}
```

**为什么可行**

- 在 Go 1.22 之前，`ServeMux` 只按路径匹配，因此每个处理器都以 `switch r.Method` 和手写的 405 处理开始。模式 `"POST /events"` 把它移到了路由表中，一目了然。
- `"GET /events/{source}"` 捕获一个路径段。`r.PathValue("source")` 将其读回——不需要 `strings.Split(r.URL.Path, "/")`，也没有差一错误。
- mux 在 `NewServer` 中构建一次并保存。在每个请求中注册会反复注册同一个模式，而 `ServeMux` 会对此 panic。
- `Server` 实现了 `ServeHTTP` 方法，因此它*就是*一个 `http.Handler`。mux 保持不导出，第五阶段可以把整个 `Server` 交给 `http.Server`，第六阶段可以把它包装进中间件，而两者都不需要知道里面有一个 mux。

**关键细节：**`405 Method Not Allowed` 是免费得到的。当路径匹配已注册的模式但方法不匹配时，`ServeMux` 会自行返回 405 并设置 `Allow`——你的处理器根本不会运行。这只有因为方法是模式的一部分才会发生；单纯注册 `"/events"` 会把 `DELETE` 送到 `handleIngest`。

**关键细节：**这里 `errors.Is(err, ErrInvalidEvent)` 是在做真正的工作，而不是走形式。`Store.Add` 失败的原因可能是*客户端*的错（坏事件 → 400），或者在更大的系统中是*服务器*的错（→ 500）。第一阶段的哨兵错误让一个 `if` 就能区分这两种情况。匹配 `err.Error()` 文本或许能工作，直到有人改写了消息措辞。

**关键细节：**空数组测试断言的是原始响应体，而不是解码后的值——`json.Unmarshal` 会愉快地把 `null` 和 `[]` 都解码为 nil 切片，因此即使 bug 存在，对解码值的断言也会通过。第二阶段的决定——返回 `[]Event{}` 而不是 `nil`——才使得响应体是 `[]`。

**参考资料**

- Go 1.22 release notes — enhanced ServeMux patterns: https://go.dev/blog/routing-enhancements
- pkg.go.dev — http.ServeMux: https://pkg.go.dev/net/http#ServeMux
- pkg.go.dev — http.Request.PathValue: https://pkg.go.dev/net/http#Request.PathValue
- pkg.go.dev — httptest.NewRecorder: https://pkg.go.dev/net/http/httptest#NewRecorder
