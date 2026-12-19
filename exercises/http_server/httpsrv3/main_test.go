// httpsrv3
// 用 encoding/json 解码 JSON 请求体并编码 JSON 响应。

// I AM NOT DONE
package main_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type echoReq struct {
	Name string `json:"name"`
}

type echoResp struct {
	Greeting string `json:"greeting"`
}

// echoHandler 解码 {"name": "..."}，并响应
// {"greeting": "Hello, <name>!"}，Content-Type 为 application/json。
func echoHandler(w http.ResponseWriter, r *http.Request) {
	// FIXME：解码 JSON 请求体，设置 JSON 内容类型，然后编码回复。
	_ = w
	_ = r
}

func TestEchoHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/echo", strings.NewReader(`{"name":"Go"}`))
	rec := httptest.NewRecorder()
	echoHandler(rec, req)

	res := rec.Result()
	if ct := res.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("want Content-Type application/json, got %q", ct)
	}
	var got echoResp
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.Greeting != "Hello, Go!" {
		t.Errorf("want greeting %q, got %q", "Hello, Go!", got.Greeting)
	}
}
