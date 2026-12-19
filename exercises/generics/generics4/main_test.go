// generics4
// 编写泛型 Reduce，将任意切片折叠为单个累积值。

// I AM NOT DONE
package main_test

import "testing"

// Reduce 将 items 折叠进累加器：从 init 开始，依次对当前累加器和
// 每个元素应用 f，并返回结果。
func Reduce[A, B any](items []A, init B, f func(B, A) B) B {
	// FIXME：左折叠：从 init 开始，依次把每个元素合并进累加器。
	return init
}

func TestReduceSum(t *testing.T) {
	sum := Reduce([]int{1, 2, 3, 4}, 0, func(acc, n int) int { return acc + n })
	if sum != 10 {
		t.Errorf("want 10, got %d", sum)
	}
}

func TestReduceConcat(t *testing.T) {
	got := Reduce([]string{"a", "b", "c"}, "", func(acc, s string) string { return acc + s })
	if got != "abc" {
		t.Errorf("want \"abc\", got %q", got)
	}
}
