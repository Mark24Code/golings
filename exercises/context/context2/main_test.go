// context2
// context.WithTimeout 会在一段时间后自行取消。
// 让 doWork 在 context 完成时提前中止并返回 ctx.Err()。

// I AM NOT DONE
package main_test

import (
	"context"
	"testing"
	"time"
)

// doWork 模拟耗时 d 的工作，但如果 context 先被取消，必须提前停止并返回
// ctx.Err()。工作按时完成时返回 nil。
func doWork(ctx context.Context, d time.Duration) error {
	// FIXME：在工作完成和 context 完成之间做 select。
	time.Sleep(d)
	return nil
}

func TestWorkTimesOut(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	err := doWork(ctx, time.Second)
	if err == nil {
		t.Fatal("expected a timeout error")
	}
	if err != context.DeadlineExceeded {
		t.Errorf("want context.DeadlineExceeded, got %v", err)
	}
}

func TestWorkCompletes(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if err := doWork(ctx, 5*time.Millisecond); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
