// 从前面的阶段沿用，已经解答完成。请阅读，不要修改。
package logingest

import (
	"encoding/json"
	"errors"
	"net/http"
)

// Server 通过 HTTP 暴露一个 Store。mux 在 NewServer 中构建一次并保存——
// 在每个请求中注册路由既慢又有竞争问题。
type Server struct {
	store *Store
	mux   *http.ServeMux
}

// NewServer 返回一个为 store 提供服务的 Server。
func NewServer(store *Store) *Server {
	s := &Server{store: store, mux: http.NewServeMux()}
	s.mux.HandleFunc("POST /events", s.handleIngest)
	s.mux.HandleFunc("GET /events/{source}", s.handleBySource)
	return s
}

// ServeHTTP 委托给 mux，这正是让 Server 成为 http.Handler 而又不向调用方
// 暴露 mux 本身的方式。
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

// handleIngest 接受一个 JSON 编码的 Event。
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

// handleBySource 以 JSON 数组的形式返回某个 source 的已存储事件。
func (s *Server) handleBySource(w http.ResponseWriter, r *http.Request) {
	events := s.store.BySource(r.PathValue("source"))
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(events); err != nil {
		http.Error(w, "could not encode events", http.StatusInternalServerError)
	}
}
