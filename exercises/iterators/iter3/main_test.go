// iter3
// slices.Collect(seq) 把一个 iter.Seq[V] 排空到一个 []V。它不接收
// iter.Seq2[K, V]；要收集成对迭代器的值，你首先要把它投影
// 为一个单值迭代器。valuesOf 就是那个适配器。

// I AM NOT DONE
package main_test

import (
	"iter"
	"maps"
	"slices"
	"testing"
)

// valuesOf 把键/值迭代器适配成只产出值的迭代器，以便
// 结果可以传给 slices.Collect。
func valuesOf[K, V any](seq iter.Seq2[K, V]) iter.Seq[V] {
	return func(yield func(V) bool) {
		// FIXME：遍历 seq 的 (key, value) 对，并且只 yield 每对的
		// value，让这里返回 iter.Seq[V]。现在它什么都没 yield。
		_ = seq
	}
}

func TestValuesOf(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2, "c": 3}
	got := slices.Collect(valuesOf(maps.All(m)))
	slices.Sort(got)
	if want := []int{1, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("want %v, got %v", want, got)
	}
}
