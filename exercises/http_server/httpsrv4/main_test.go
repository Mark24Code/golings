// httpsrv4
// 用中间件（一个 func(http.Handler) http.Handler）包装处理器。

// I AM NOT DONE
package main_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// withHeader 返回一个中间件，它在调用下一个处理器之前
// 设置响应头 "X-App"。
func withHeader(value string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// FIXME：设置头部，然后调用下一个处理器，让调用链继续。
		})
	}
}

func TestWithHeader(t *testing.T) {
	called := false
	final := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})
	h := withHeader("golings")(final)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if !called {
		t.Error("middleware did not call the next handler")
	}
	if got := rec.Result().Header.Get("X-App"); got != "golings" {
		t.Errorf("want X-App golings, got %q", got)
	}
}
