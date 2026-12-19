// testadv3 — httptest
// net/http/httptest 无需真实网络即可测试 HTTP 处理器：构造请求、
// 记录响应、对其进行断言。实现该处理器。

// I AM NOT DONE
package main_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// pingHandler 应以状态码 200 和响应体 "pong" 进行响应。
func pingHandler(w http.ResponseWriter, r *http.Request) {
	// FIXME：将响应体 "pong" 写入 w，并检查写入错误。
	_ = w
}

func TestPingHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	rec := httptest.NewRecorder()

	pingHandler(rec, req)

	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		t.Errorf("want status 200, got %d", res.StatusCode)
	}
	body, _ := io.ReadAll(res.Body)
	if string(body) != "pong" {
		t.Errorf("want body %q, got %q", "pong", string(body))
	}
}
