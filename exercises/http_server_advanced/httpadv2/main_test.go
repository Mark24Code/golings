// httpadv2
// Go 1.22 的 ServeMux 支持方法 + 通配符模式，例如
// "GET /users/{id}/posts/{postID}"。r.PathValue("postID") 返回那个路径
// 段 —— 但仅当名称与模式中的 {wildcard} 完全匹配时。

// I AM NOT DONE
package main_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users/{id}/posts/{postID}", func(w http.ResponseWriter, r *http.Request) {
		// FIXME："post_id" 不是模式中的通配符，所以 PathValue 返回
		// ""。用完全一致的通配符名称读取该值：r.PathValue("postID")。
		postID := r.PathValue("post_id")
		if _, err := w.Write([]byte(postID)); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	return mux
}

func TestPathValue(t *testing.T) {
	srv := httptest.NewServer(newRouter())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/users/7/posts/42")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if string(body) != "42" {
		t.Errorf("want 42, got %q", string(body))
	}
}
