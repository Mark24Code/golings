// slog3
// slog.Handler 决定每条记录发生什么。实现一个 handler 就能在测试中
// 于内存里捕获日志。除了 Handle 之外所有方法都已提供，
// Handle 必须记录消息。

// I AM NOT DONE
package main_test

import (
	"context"
	"log/slog"
	"testing"
)

// MemHandler 收集它处理的每条记录的消息。
type MemHandler struct {
	msgs *[]string
}

func (h MemHandler) Enabled(context.Context, slog.Level) bool { return true }
func (h MemHandler) WithAttrs([]slog.Attr) slog.Handler       { return h }
func (h MemHandler) WithGroup(string) slog.Handler            { return h }

func (h MemHandler) Handle(_ context.Context, r slog.Record) error {
	// FIXME：把记录的消息（r.Message）追加到 h.msgs 指向的切片。
	// 目前它什么也不记录，所以测试看不到任何日志。
	return nil
}

func TestMemHandler(t *testing.T) {
	var msgs []string
	logger := slog.New(MemHandler{msgs: &msgs})
	logger.Info("hello")
	logger.Warn("careful")
	if len(msgs) != 2 || msgs[0] != "hello" || msgs[1] != "careful" {
		t.Errorf("want [hello careful], got %v", msgs)
	}
}
