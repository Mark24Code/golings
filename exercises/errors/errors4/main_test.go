// errors4
// panic/recover 是 Go 的最后手段，而不是常规错误处理。
// 使用 deferred 函数从 panic 中恢复，并将其转换为错误。

// I AM NOT DONE
package main_test

import (
	"testing"
)

// safeRun 调用 fn；如果 fn panic，则通过具名返回值恢复并返回非 nil 错误。
// 如果 fn 没有 panic，则返回 nil。
func safeRun(fn func()) (err error) {
	// FIXME：defer 一个调用 recover() 的函数；在值非 nil 时设置具名错误。
	fn()
	return nil
}

func TestSafeRunRecovers(t *testing.T) {
	err := safeRun(func() { panic("boom") })
	if err == nil {
		t.Errorf("expected an error after recovering from a panic")
	}
}

func TestSafeRunNoPanic(t *testing.T) {
	err := safeRun(func() {})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
