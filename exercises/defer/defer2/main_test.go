// defer2
// defer 是保证清理在每条返回路径上运行的惯用方式
// （经典的 `f, _ := os.Open(...); defer f.Close()` 模式）。

// I AM NOT DONE
package main_test

import "testing"

type Resource struct{ closed bool }

func (r *Resource) Close() { r.closed = true }

// process 必须在返回前关闭 r，无论是否提前返回。
func process(r *Resource, early bool) {
	// FIXME：在开头 defer Close，让它能在每条返回路径上运行。

	if early {
		return
	}
	// ... 想象这里有更多工作 ...
}

func TestDeferCleanup(t *testing.T) {
	r1 := &Resource{}
	process(r1, true)
	if !r1.closed {
		t.Error("resource not closed on the early-return path")
	}

	r2 := &Resource{}
	process(r2, false)
	if !r2.closed {
		t.Error("resource not closed on the normal-return path")
	}
}
