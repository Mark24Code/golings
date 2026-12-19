// pprof3
// 为副作用而导入 net/http/pprof，会在 http.DefaultServeMux 上注册
// /debug/pprof/ 处理器。使用自己 mux 的服务器不会暴露它们，
// 除非把该路径前缀转发给默认 mux。

// I AM NOT DONE
package main_test

import (
	"net/http"
	"net/http/httptest"
	_ "net/http/pprof"
	"testing"
)

func newDebugServer() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	// FIXME：pprof 处理器位于 http.DefaultServeMux 上。转发该前缀，
	// 让这个服务器暴露它们：
	//   mux.Handle("/debug/pprof/", http.DefaultServeMux)
	return mux
}

func TestPprofEndpoint(t *testing.T) {
	srv := httptest.NewServer(newDebugServer())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/debug/pprof/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("want 200 from /debug/pprof/, got %d", resp.StatusCode)
	}
}
