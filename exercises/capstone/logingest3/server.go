// logingest3
// 第三阶段把存储放到 HTTP 后面。Go 1.22 为 ServeMux 带来了方法和通配符模式，
// 因此路由表就是 mux 本身，而不是手写的对 r.Method 的 switch 和对路径的
// strings.Split。

// I AM NOT DONE
package logingest

import "net/http"

// Server 通过 HTTP 暴露一个 Store。mux 在 NewServer 中构建一次并保存——
// 在每个请求中注册路由既慢又有竞争问题。
type Server struct {
	store *Store
	mux   *http.ServeMux
}

// NewServer 返回一个为 store 提供服务的 Server。
func NewServer(store *Store) *Server {
	s := &Server{store: store, mux: http.NewServeMux()}
	// FIXME：使用 Go 1.22 的方法加通配符模式，通过 HandleFunc 在 s.mux 上
	// 注册两条路由：
	//
	//	s.mux.HandleFunc("POST /events", s.handleIngest)
	//	s.mux.HandleFunc("GET /events/{source}", s.handleBySource)
	//
	// 目前什么都没有注册，因此 mux 对每个请求都返回 404，下面的测试一个
	// 也无法通过。
	return s
}

// ServeHTTP 委托给 mux，这正是让 Server 成为 http.Handler 而又不向调用方
// 暴露 mux 本身的方式。
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

// handleIngest 接受一个 JSON 编码的 Event。
//
// 不是合法 JSON 的请求体返回 400 Bad Request。被存储拒绝的事件也返回 400
// ——无论哪种情况都是客户端发送了错误内容。成功存储的事件返回 201 Created
// 和空响应体。
func (s *Server) handleIngest(w http.ResponseWriter, r *http.Request) {
	// FIXME：用 json.NewDecoder 把 r.Body 解码为一个 Event，交给
	// s.store.Add，并写出上面描述的状态码。使用 errors.Is(err, ErrInvalidEvent)
	// 识别被拒绝的事件，而不是比较错误字符串。
	//
	// 你需要导入 "encoding/json" 和 "errors"。
	//
	// 目前这里什么都不写，因此 net/http 发送 200，事件也从未被存储。
}

// handleBySource 以 JSON 数组的形式返回某个 source 的已存储事件。
func (s *Server) handleBySource(w http.ResponseWriter, r *http.Request) {
	// FIXME：用 r.PathValue("source") 读取 source 路径段——这就是获取路由
	// 模式中 {source} 通配符值的方式——向存储请求其事件，将 Content-Type
	// 设为 application/json，然后编码它们。
	//
	// 注意 Store.BySource 对未知 source 返回空切片而不是 nil。这是有意的：
	// json 会把 nil 切片编码为 null，把空切片编码为 []，而执行 data.forEach()
	// 的客户端会在 null 上出错。
	//
	// 目前这里什么都不写，因此响应体是空的而不是 []。
}
