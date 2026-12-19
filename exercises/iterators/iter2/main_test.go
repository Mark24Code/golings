// iter2
// iter.Seq2[K, V] 是 func(yield func(K, V) bool) —— 一个遍历成对值的迭代器，
// 就像遍历映射或切片的索引/值。Enumerate 为每个元素配上其索引，
// 所以 yield 的第一个值是索引，第二个值是元素。

// I AM NOT DONE
package main_test

import (
	"iter"
	"slices"
	"testing"
)

// Enumerate 为 s 的每个元素 yield (index, value)。
func Enumerate(s []int) iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		for i, v := range s {
			// FIXME：这对值被以错误的顺序 yield 了。它应该是
			// (index, value) —— yield(i, v) —— 而不是 (value, index)。
			if !yield(v, i) {
				return
			}
		}
	}
}

func TestEnumerate(t *testing.T) {
	var idxs, vals []int
	for i, v := range Enumerate([]int{10, 20, 30}) {
		idxs = append(idxs, i)
		vals = append(vals, v)
	}
	if !slices.Equal(idxs, []int{0, 1, 2}) || !slices.Equal(vals, []int{10, 20, 30}) {
		t.Errorf("want idx [0 1 2] val [10 20 30], got idx %v val %v", idxs, vals)
	}
}
