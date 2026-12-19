// morefn1 — 递归
// 函数可以调用自身。每次递归都需要一个基本情况来停止。
// 递归实现 factorial。

// I AM NOT DONE
package main_test

import "testing"

// factorial 返回 n!（其中 0! == 1）。
func factorial(n int) int {
	// FIXME：基本情况 n<=1 返回 1；否则对 n-1 递归。
	return 0
}

func TestFactorial(t *testing.T) {
	cases := map[int]int{0: 1, 1: 1, 5: 120, 6: 720}
	for in, want := range cases {
		if got := factorial(in); got != want {
			t.Errorf("factorial(%d) = %d, want %d", in, got, want)
		}
	}
}
