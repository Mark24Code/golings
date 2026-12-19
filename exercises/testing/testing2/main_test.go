// testing2
// 让测试通过！
//
// abs 是正确的。这个测试每次都失败，因为它未经任何检查就报告失败。
// 让它只在 abs 错误时才失败。

// I AM NOT DONE
package main_test

import "testing"

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func TestAbs(t *testing.T) {
	got := abs(-3)
	// FIXME：在报告之前先将 got 与你期望的值进行比较。
	t.Errorf("abs(-3) = %d, want 3", got)
}
