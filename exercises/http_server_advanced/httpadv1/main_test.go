// httpadv1
// net/http 的 CrossOriginProtection（Go 1.25）利用浏览器的 Sec-Fetch-Site
// 元数据阻止跨站、改变状态的请求 —— 无需令牌或 cookie 的 CSRF 防御。
// 通过它包装你的处理器来启用它。

// I AM NOT DONE
package main_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// protect 应包装 h，使跨站的不安全请求（如 POST）被拒绝。
func protect(h http.Handler) http.Handler {
	// FIXME：返回 http.NewCrossOriginProtection().Handler(h)，而不是裸处理器，
	// 这样跨站 POST 就会被阻止。
	return h
}

func TestCrossOriginBlocked(t *testing.T) {
	base := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	srv := httptest.NewServer(protect(base))
	defer srv.Close()

	req, err := http.NewRequest(http.MethodPost, srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Sec-Fetch-Site", "cross-site")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		t.Error("a cross-site POST should be rejected, but got 200")
	}
}
