// pprof1
// runtime/pprof 会写入 CPU profile，之后你用 `go tool pprof` 来查看。
// StartCPUProfile(w) 开始采样；只有在你调用 StopCPUProfile 时，
// profile 才会被刷新到 w。忘了它，输出就会一直是空的。

// I AM NOT DONE
package main_test

import (
	"bytes"
	"io"
	"runtime/pprof"
	"testing"
)

// captureCPUProfile 对 work 进行性能分析，并把 profile 写入 w。
func captureCPUProfile(w io.Writer, work func()) error {
	if err := pprof.StartCPUProfile(w); err != nil {
		return err
	}
	// FIXME：不调用 StopCPUProfile，profile 就永远不会刷新到 w。请在运行 work 之前，
	// 就在这里添加 `defer pprof.StopCPUProfile()`。
	work()
	return nil
}

func TestCaptureCPUProfile(t *testing.T) {
	var buf bytes.Buffer
	err := captureCPUProfile(&buf, func() {
		sum := 0
		for i := range 1_000_000 {
			sum += i
		}
		_ = sum
	})
	if err != nil {
		t.Fatal(err)
	}
	if buf.Len() == 0 {
		t.Error("expected a non-empty CPU profile — did you call StopCPUProfile?")
	}
}
