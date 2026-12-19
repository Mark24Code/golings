// slog1
// log/slog（Go 1.21）是标准库中的结构化日志。handler 有一个最低级别，
// 会丢弃低于它的记录。这里 handler 被钉在 LevelWarn，所以 Info 消息
// 会消失。

// I AM NOT DONE
package main_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

// logInfo 使用文本 handler 向 w 写入一条 Info 级别的消息。
func logInfo(w *bytes.Buffer, msg string) {
	// FIXME：该 handler 会丢弃低于 LevelWarn 的任何内容，所以 Info 永远不会出现。
	// 把 Level 设为 slog.LevelInfo。
	h := slog.NewTextHandler(w, &slog.HandlerOptions{Level: slog.LevelWarn})
	slog.New(h).Info(msg)
}

func TestLogInfo(t *testing.T) {
	var buf bytes.Buffer
	logInfo(&buf, "server started")
	if !strings.Contains(buf.String(), "server started") {
		t.Errorf("expected the Info line in output, got %q", buf.String())
	}
}
