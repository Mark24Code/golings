// slog2
// logger.With(attrs...) 返回一个 NEW logger，它写出的每条记录都携带
// 那些属性。它不会修改接收者 —— 你必须使用它返回的 logger。

// I AM NOT DONE
package main_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

// logWithService 记录 msg，并且必须给每行打上 service=api 标签。
func logWithService(w *bytes.Buffer, msg string) {
	logger := slog.New(slog.NewTextHandler(w, nil))
	// FIXME：With() 返回一个新的 logger；它的结果在这里被丢弃了，所以
	// service 属性永远不会到达输出。把它赋值回 logger。
	logger.With("service", "api")
	logger.Info(msg)
}

func TestLogWithService(t *testing.T) {
	var buf bytes.Buffer
	logWithService(&buf, "ok")
	if out := buf.String(); !strings.Contains(out, "service=api") {
		t.Errorf("expected service=api attribute, got %q", out)
	}
}
