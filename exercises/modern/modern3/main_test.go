// modern3
// Go 1.23：for-range 可以遍历一个迭代器函数。iter.Seq[V] 是
// func(yield func(V) bool) —— 为每个值调用 yield；如果它返回 false
// 就停止。实现迭代器的函数体。

// I AM NOT DONE
package main_test

import (
	"iter"
	"testing"
)

// countUp 返回一个 yield 1, 2, ..., n 的迭代器。
func countUp(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		// FIXME：循环 1..n 并 yield 每个值；如果 yield 返回 false 就提前停止。
	}
}

func TestCountUp(t *testing.T) {
	var got []int
	for v := range countUp(3) {
		got = append(got, v)
	}
	if len(got) != 3 || got[0] != 1 || got[1] != 2 || got[2] != 3 {
		t.Errorf("want [1 2 3], got %v", got)
	}
}
