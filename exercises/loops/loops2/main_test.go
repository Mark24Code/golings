// loops2
// 让测试通过！
//
// Go 没有 while 关键字：只有条件的 for 就是 while 循环。
// halvings 统计 n 在降到 1 之前可以被减半多少次。

// I AM NOT DONE
package main_test

import "testing"

func halvings(n int) int {
	steps := 0
	// FIXME：当 n 大于 1 时，持续将 n 减半（n /= 2）并计数步骤。
	return steps
}

func TestHalvings(t *testing.T) {
	cases := map[int]int{1: 0, 2: 1, 8: 3, 10: 3}
	for n, want := range cases {
		if got := halvings(n); got != want {
			t.Errorf("halvings(%d) = %d, want %d", n, got, want)
		}
	}
}
