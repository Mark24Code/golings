// stdlib3 — slices
// slices 包（Go 1.21+）提供了针对切片的泛型辅助函数。
// 按降序排列这些数字。

// I AM NOT DONE
package main_test

import (
	"slices"
	"testing"
)

// sortDesc 返回一个新切片，其中的 nums 从大到小排序。
func sortDesc(nums []int) []int {
	out := slices.Clone(nums)
	// FIXME：先升序排序再反转——或者用自定义比较函数排序。
	return out
}

func TestSortDesc(t *testing.T) {
	got := sortDesc([]int{3, 1, 2, 5, 4})
	want := []int{5, 4, 3, 2, 1}
	if !slices.Equal(got, want) {
		t.Errorf("want %v, got %v", want, got)
	}
}
