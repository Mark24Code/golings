// select2
// 在 select 中把接收与 time.After 配对即可实现超时。

// I AM NOT DONE
package main_test

import (
	"testing"
	"time"
)

// recvOrTimeout 最多等待 d 时长，从 ch 接收一个值。
// 如果值到达则返回 (value, true)，超时则返回 (0, false)。
func recvOrTimeout(ch <-chan int, d time.Duration) (int, bool) {
	// FIXME：在 `case v := <-ch:`（返回 v, true）和
	// `case <-time.After(d):`（返回 0, false）之间 select。
	v := <-ch
	return v, true
}

func TestRecvGetsValue(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 9
	if v, ok := recvOrTimeout(ch, time.Second); !ok || v != 9 {
		t.Errorf("want (9,true), got (%d,%v)", v, ok)
	}
}

func TestRecvTimesOut(t *testing.T) {
	ch := make(chan int) // 永远不会发送任何值
	if _, ok := recvOrTimeout(ch, 10*time.Millisecond); ok {
		t.Errorf("expected a timeout (ok=false)")
	}
}
