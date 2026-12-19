package logingest

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// record 解码中间件预期输出的那条 JSON 日志行。
func record(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()
	line := strings.TrimSpace(buf.String())
	if line == "" {
		t.Fatal("nothing was logged: is the handler actually wrapped?")
	}
	if strings.Count(line, "\n") > 0 {
		t.Fatalf("expected exactly one log record, got:\n%s", line)
	}
	var rec map[string]any
	if err := json.Unmarshal([]byte(line), &rec); err != nil {
		t.Fatalf("log line is not JSON (%v): %s", err, line)
	}
	return rec
}

// serve 让一个请求通过日志中间件，并返回记录器以及捕获的日志输出。
func serve(t *testing.T, h http.Handler, method, target string) (*httptest.ResponseRecorder, *bytes.Buffer) {
	t.Helper()
	var buf bytes.Buffer
	wrapped := WithLogging(h, NewLogger(&buf, slog.LevelInfo))

	rec := httptest.NewRecorder()
	wrapped.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	return rec, &buf
}

func TestLoggerWritesJSONToTheGivenWriter(t *testing.T) {
	var buf bytes.Buffer
	log := NewLogger(&buf, slog.LevelInfo)
	log.Info("hello", "key", "value")

	if buf.Len() == 0 {
		t.Fatal("NewLogger wrote nothing to the provided writer")
	}
	var rec map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &rec); err != nil {
		t.Fatalf("output is not JSON (%v): %s", err, buf.String())
	}
	if rec["msg"] != "hello" || rec["key"] != "value" {
		t.Errorf("record = %v, want msg=hello key=value", rec)
	}
}

func TestLoggerRespectsLevel(t *testing.T) {
	var buf bytes.Buffer
	log := NewLogger(&buf, slog.LevelWarn)

	log.Info("should be dropped")
	if buf.Len() != 0 {
		t.Errorf("Info was logged at LevelWarn: %s", buf.String())
	}

	// 进行断言，这样测试就不会仅仅因为日志器根本没有写入 buf 而通过。
	log.Warn("should be kept")
	if buf.Len() == 0 {
		t.Error("Warn was dropped at LevelWarn, or the logger is not writing to the given writer")
	}
}

func TestMiddlewareLogsMethodPathAndStatus(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})
	rec, buf := serve(t, h, http.MethodPost, "/events")

	if rec.Code != http.StatusCreated {
		t.Errorf("client saw status %d, want %d — the wrapper swallowed WriteHeader",
			rec.Code, http.StatusCreated)
	}

	got := record(t, buf)
	if got["msg"] != "request" {
		t.Errorf("msg = %v, want %q", got["msg"], "request")
	}
	if got["method"] != http.MethodPost {
		t.Errorf("method = %v, want %q", got["method"], http.MethodPost)
	}
	if got["path"] != "/events" {
		t.Errorf("path = %v, want %q", got["path"], "/events")
	}
	// JSON 数字会解码为 float64。
	if got["status"] != float64(http.StatusCreated) {
		t.Errorf("status = %v, want %d", got["status"], http.StatusCreated)
	}
	if _, ok := got["duration"]; !ok {
		t.Error("no duration attribute was logged")
	}
}

// 写入响应体但不调用 WriteHeader 的处理器仍然会发送 200。在这里记录 0
// 正是这个测试要固定住的 bug。
func TestMiddlewareDefaultsStatusTo200(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if _, err := w.Write([]byte("ok")); err != nil {
			t.Errorf("write: %v", err)
		}
	})
	rec, buf := serve(t, h, http.MethodGet, "/healthz")

	if rec.Code != http.StatusOK {
		t.Errorf("client saw status %d, want %d", rec.Code, http.StatusOK)
	}
	if got := record(t, buf); got["status"] != float64(http.StatusOK) {
		t.Errorf("status = %v, want %d — a handler that never calls WriteHeader still sends 200",
			got["status"], http.StatusOK)
	}
}

// 中间件必须是透明的：响应体仍然能到达客户端。
func TestMiddlewarePassesTheBodyThrough(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if _, err := w.Write([]byte("payload")); err != nil {
			t.Errorf("write: %v", err)
		}
	})
	rec, _ := serve(t, h, http.MethodGet, "/")

	if got := rec.Body.String(); got != "payload" {
		t.Errorf("body = %q, want %q", got, "payload")
	}
}

// 一个请求，一条记录——在进入时记录一次、出去时又记录一次的中间件会带来
// 双倍日志量，却没有提供任何额外信息。
func TestMiddlewareLogsExactlyOneRecordPerRequest(t *testing.T) {
	h := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {})
	_, buf := serve(t, h, http.MethodGet, "/")

	// 缓冲区为空时 record 会致命失败，因此“什么都没记录”无法通过没有换行
	// 来蒙混过这个测试。
	record(t, buf)
}
