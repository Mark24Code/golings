// loops3
// 让测试通过！
//
// sumUntilNegative 按顺序累加数字，跳过零，并在遇到
// 第一个负数时停止。使用 continue 和 break。

// I AM NOT DONE
package main_test

import "testing"

func sumUntilNegative(nums []int) int {
	total := 0
	for i := 0; i < len(nums); i++ {
		// FIXME：用 continue 跳过零，用 break 在遇到负数时停止。
		total += nums[i]
	}
	return total
}

func TestSumUntilNegative(t *testing.T) {
	if got := sumUntilNegative([]int{3, 0, 4, -1, 100}); got != 7 {
		t.Errorf("sumUntilNegative([3 0 4 -1 100]) = %d, want 7", got)
	}
	if got := sumUntilNegative([]int{-5, 1}); got != 0 {
		t.Errorf("sumUntilNegative([-5 1]) = %d, want 0", got)
	}
}
