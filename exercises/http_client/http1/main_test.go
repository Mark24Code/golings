// http1 — HTTP 客户端
// net/http 发起请求。http.Get 执行 GET；始终关闭响应
// body。测试启动一个本地 httptest.Server，因此调用是确定性的。

// I AM NOT DONE
package main_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// fetch 向 url 发出 GET 请求，并把响应体作为字符串返回。
func fetch(url string) (string, error) {
	// FIXME：GET 该 url，延迟关闭 body，并读取全部内容。
	return "", nil
}

func TestFetch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "pong")
	}))
	defer srv.Close()

	got, err := fetch(srv.URL)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "pong" {
		t.Errorf("want pong, got %q", got)
	}
}
