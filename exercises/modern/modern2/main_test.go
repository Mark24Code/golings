// modern2
// Go 1.22：for-range 循环可以直接遍历一个整数——
// `for i := range n` 会以 i = 0, 1, ..., n-1 运行。

// I AM NOT DONE
package main_test

import "testing"

// sumTo 用对整数 range 计算 0 + 1 + ... + (n-1)。
func sumTo(n int) int {
	total := 0
	// FIXME：对整数 n 进行 range 并累加。
	return total
}

func TestSumTo(t *testing.T) {
	if got := sumTo(5); got != 10 {
		t.Errorf("want 10, got %d", got)
	}
	if got := sumTo(0); got != 0 {
		t.Errorf("want 0, got %d", got)
	}
}
