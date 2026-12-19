// httpsrv1
// 编写一个 http.HandlerFunc，并用 httptest 测试它，无需真实网络。

// I AM NOT DONE
package main_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// greetHandler 响应 "Hello, <name>!"，其中 name 来自
// "name" 查询参数，默认为 "world"。
func greetHandler(w http.ResponseWriter, r *http.Request) {
	// FIXME：读取 name 查询参数（默认 "world"）并写出问候语。
	_ = w
	_ = r
}

func TestGreetHandlerDefault(t *testing.T) {
	rec := httptest.NewRecorder()
	greetHandler(rec, httptest.NewRequest(http.MethodGet, "/greet", nil))
	if body, _ := io.ReadAll(rec.Result().Body); string(body) != "Hello, world!" {
		t.Errorf("want %q, got %q", "Hello, world!", string(body))
	}
}

func TestGreetHandlerWithName(t *testing.T) {
	rec := httptest.NewRecorder()
	greetHandler(rec, httptest.NewRequest(http.MethodGet, "/greet?name=Go", nil))
	if body, _ := io.ReadAll(rec.Result().Body); string(body) != "Hello, Go!" {
		t.Errorf("want %q, got %q", "Hello, Go!", string(body))
	}
}
