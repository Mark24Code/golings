// select3
// `default` 分支让 select 变为非阻塞：当其他分支都没有就绪时，
// 它立即运行而不是等待。

// I AM NOT DONE
package main_test

import (
	"testing"
)

// tryReceive 如果 ch 当前就有值就绪则返回 (value, true)，
// 否则不阻塞地返回 (0, false)。
func tryReceive(ch <-chan int) (int, bool) {
	// FIXME：使用一个包含 `case v := <-ch:` 和 `default:` 分支的 select，
	// 这样当没有就绪内容时它会立即返回。
	v := <-ch
	return v, true
}

func TestTryReceiveReady(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 5
	if v, ok := tryReceive(ch); !ok || v != 5 {
		t.Errorf("want (5,true), got (%d,%v)", v, ok)
	}
}

func TestTryReceiveEmpty(t *testing.T) {
	ch := make(chan int)
	if _, ok := tryReceive(ch); ok {
		t.Errorf("expected (_,false) on an empty channel")
	}
}
