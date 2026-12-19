// modern1
// Go 1.21 新增了内置的 min 和 max（任意有序类型，两个或更多参数）以及
// clear（清空映射或将切片置零）。无需 import。

// I AM NOT DONE
package main_test

import "testing"

// bounds 返回三个整数中的最小值和最大值。
func bounds(a, b, c int) (lo, hi int) {
	// FIXME：使用内置的 min 和 max。
	return 0, 0
}

// wipe 原地清空映射。
func wipe(m map[string]int) {
	// FIXME：使用内置的 clear。
}

func TestBounds(t *testing.T) {
	lo, hi := bounds(3, 1, 2)
	if lo != 1 || hi != 3 {
		t.Errorf("want lo=1 hi=3, got lo=%d hi=%d", lo, hi)
	}
}

func TestWipe(t *testing.T) {
	m := map[string]int{"a": 1, "b": 2}
	wipe(m)
	if len(m) != 0 {
		t.Errorf("want empty map, got %v", m)
	}
}
