// httpsrv2
// 使用 Go 1.22 的方法 + 路径模式，用 http.ServeMux 路由请求。

// I AM NOT DONE
package main_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// userHandler 响应 "user <id>"，id 取自路径——
// 例如 GET /users/42 -> "user 42"。
func userHandler(w http.ResponseWriter, r *http.Request) {
	// FIXME：读取 {id} 路径值并把它写回。
	_ = w
	_ = r
}

// newMux 连接各条路由。
func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	// FIXME：为 GET 方法 + 路径模式注册处理器。
	return mux
}

func TestUserRoute(t *testing.T) {
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/users/42", nil))
	res := rec.Result()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("want 200, got %d", res.StatusCode)
	}
	if body, _ := io.ReadAll(res.Body); string(body) != "user 42" {
		t.Errorf("want %q, got %q", "user 42", string(body))
	}
}

func TestWrongMethodIsRejected(t *testing.T) {
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/users/42", nil))
	if got := rec.Result().StatusCode; got != http.StatusMethodNotAllowed {
		t.Errorf("want 405 for POST, got %d", got)
	}
}
