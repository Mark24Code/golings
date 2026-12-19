// morefn2 — 可变参数函数
// 可变参数（nums ...int）接受任意数量的参数，在函数内部
// 表现为切片。切片可以用 slice... 展开。

// I AM NOT DONE
package main_test

import "testing"

// sum 返回其所有参数的总和。
func sum(nums ...int) int {
	total := 0
	// FIXME：遍历可变参数切片，累加每个值。
	return total
}

func TestSum(t *testing.T) {
	if got := sum(1, 2, 3); got != 6 {
		t.Errorf("sum(1,2,3) = %d, want 6", got)
	}
	if got := sum(); got != 0 {
		t.Errorf("sum() = %d, want 0", got)
	}
	nums := []int{4, 5, 6}
	if got := sum(nums...); got != 15 { // 将切片展开传入可变参数调用
		t.Errorf("sum(nums...) = %d, want 15", got)
	}
}
