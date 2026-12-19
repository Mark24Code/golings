// iter1
// iter.Seq[V] 是 func(yield func(V) bool) —— 基于函数的 range 迭代器的形状。
// Filter 包装一个源序列，并只重新 yield 匹配谓词的值。

// I AM NOT DONE
package main_test

import (
	"iter"
	"slices"
	"testing"
)

// Filter 返回一个迭代器，遍历 seq 中 keep(v) 为 true 的元素。
func Filter[V any](seq iter.Seq[V], keep func(V) bool) iter.Seq[V] {
	return func(yield func(V) bool) {
		for v := range seq {
			// FIXME：仅当 keep(v) 为 true 时才转发 v。按当前写法每个元素都会被
			// yield，所以什么都没被过滤掉。用谓词来守卫 yield。
			if !yield(v) {
				return
			}
		}
	}
}

func TestFilter(t *testing.T) {
	src := slices.Values([]int{1, 2, 3, 4, 5, 6})
	even := Filter(src, func(n int) bool { return n%2 == 0 })
	got := slices.Collect(even)
	want := []int{2, 4, 6}
	if !slices.Equal(got, want) {
		t.Errorf("want %v, got %v", want, got)
	}
}
