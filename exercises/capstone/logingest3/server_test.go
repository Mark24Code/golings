package logingest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// 固定时间戳能让黄金 JSON 保持稳定；测试中使用真实时钟就是在等着偶发
// 失败。
var testAt = time.Date(2026, 8, 7, 12, 0, 0, 0, time.UTC)

func newTestEvent(source, msg string) Event {
	return Event{Source: source, Level: "info", Message: msg, At: testAt}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(b)
}

// do 在进程内驱动处理器。这里用 httptest.NewRecorder 就够了——真实监听器
// 会增加端口、超时和偶发失败的来源，却不会多测试任何东西。
func do(t *testing.T, s *Server, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	return rec
}

// 格式正确的事件会被接受并到达存储。
func TestIngestAcceptsValidEvent(t *testing.T) {
	store := NewStore()
	s := NewServer(store)

	rec := do(t, s, http.MethodPost, "/events", mustJSON(t, newTestEvent("api", "hello")))

	if rec.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
	if store.Len() != 1 {
		t.Errorf("store.Len() = %d, want 1", store.Len())
	}
}

// 不是 JSON 的请求体是客户端的错误，而不是服务器错误。
func TestIngestRejectsMalformedJSON(t *testing.T) {
	store := NewStore()
	s := NewServer(store)

	rec := do(t, s, http.MethodPost, "/events", "{not json")

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if store.Len() != 0 {
		t.Errorf("store.Len() = %d, want 0", store.Len())
	}
}

// 合法的 JSON 仍可能是无效事件。ErrInvalidEvent 必须以 400 的形式暴露出来。
func TestIngestRejectsInvalidEvent(t *testing.T) {
	store := NewStore()
	s := NewServer(store)

	rec := do(t, s, http.MethodPost, "/events", mustJSON(t, newTestEvent("", "no source")))

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	if store.Len() != 0 {
		t.Errorf("store.Len() = %d, want 0", store.Len())
	}
}

// {source} 通配符必须能够到达处理器，并且顺序必须保持不变。
func TestBySourceReturnsEventsInOrder(t *testing.T) {
	store := NewStore()
	for _, msg := range []string{"first", "second"} {
		if err := store.Add(newTestEvent("api", msg)); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	s := NewServer(store)

	rec := do(t, s, http.MethodGet, "/events/api", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	var got []Event
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode body %q: %v", rec.Body.String(), err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d events, want 2", len(got))
	}
	if got[0].Message != "first" || got[1].Message != "second" {
		t.Errorf("got %q then %q, want %q then %q",
			got[0].Message, got[1].Message, "first", "second")
	}
}

// 原始响应体很重要，而不只是解码后的值：执行 data.forEach() 的 JavaScript
// 客户端会在 null 上出错，在 [] 上正常工作。
func TestBySourceUnknownEncodesEmptyArrayNotNull(t *testing.T) {
	s := NewServer(NewStore())

	rec := do(t, s, http.MethodGet, "/events/nobody", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != "[]" {
		t.Errorf("body = %q, want %q", got, "[]")
	}
}

// 这正是方法模式带来的好处：mux 自己拒绝不支持的方法动词，因此没有任何
// 处理器代码运行，你也永远不需要手写这项检查。
func TestUnsupportedMethodIsRejectedByTheMux(t *testing.T) {
	s := NewServer(NewStore())

	rec := do(t, s, http.MethodDelete, "/events", "")

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
