// httpadv3
// httputil.ReverseProxy.Rewrite 是现代钩子（取代已废弃的
// Director 字段），用于重新指定请求的目标。在其中，pr.SetURL(target)
// 将出站请求指向后端，同时保留入站路径。

// I AM NOT DONE
package main_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"testing"
)

func newProxy(target *url.URL) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			// FIXME：出站请求从未指向后端，所以它不会转发到任何地方。
			// 在这里调用 pr.SetURL(target)。
			_ = pr
		},
	}
}

func TestProxyForwards(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := w.Write([]byte("from backend")); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}))
	defer backend.Close()

	target, err := url.Parse(backend.URL)
	if err != nil {
		t.Fatal(err)
	}
	front := httptest.NewServer(newProxy(target))
	defer front.Close()

	resp, err := http.Get(front.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if string(body) != "from backend" {
		t.Errorf("want %q, got %q", "from backend", string(body))
	}
}
