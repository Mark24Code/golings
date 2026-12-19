// select1
// select 等待多个通道操作，并采用其中最先就绪的那一个。
// 返回任一通道中第一个可用的值。

// I AM NOT DONE
package main_test

import (
	"testing"
)

// firstReady 返回 a 或 b 中第一个可用的值。
func firstReady(a, b <-chan int) int {
	// FIXME：使用一个 select，包含 `case v := <-a:` 和 `case v := <-b:`，
	// 从就绪的那个返回 v。
	return 0
}

func TestFirstReadyFromA(t *testing.T) {
	a := make(chan int, 1)
	b := make(chan int)
	a <- 42
	if got := firstReady(a, b); got != 42 {
		t.Errorf("want 42, got %d", got)
	}
}

func TestFirstReadyFromB(t *testing.T) {
	a := make(chan int)
	b := make(chan int, 1)
	b <- 7
	if got := firstReady(a, b); got != 7 {
		t.Errorf("want 7, got %d", got)
	}
}
