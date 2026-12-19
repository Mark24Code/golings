// context1
// context.Context 允许调用方向正在运行的工作发出取消信号。
// 让 countUntilCancelled 在 context 被取消后返回。

// I AM NOT DONE
package main_test

import (
	"context"
	"testing"
	"time"
)

// countUntilCancelled 递增计数，直到 ctx 被取消，然后返回计数。
func countUntilCancelled(ctx context.Context) int {
	count := 0
	for {
		select {
		// FIXME：添加一个在 context 完成时返回的 case。
		case <-time.After(time.Millisecond):
			count++
		}
	}
}

func TestCountStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	done := make(chan int, 1)
	go func() { done <- countUntilCancelled(ctx) }()

	select {
	case <-done:
		// 取消后返回了——很好
	case <-time.After(2 * time.Second):
		t.Fatal("countUntilCancelled never returned after cancel")
	}
}
