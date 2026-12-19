// testadv4 — 基准测试
// 基准测试（func BenchmarkXxx(*testing.B)）测量性能；用
// `go test -bench=.` 运行。Go 1.24+ 的写法是 `for b.Loop() { ... }`。
// 下面的基准测试是完整的 —— 你的任务是实现 sumSlice 使正确性测试通过
// （普通的 `go test` 只运行 Test，不运行 Benchmark）。

// I AM NOT DONE
package main_test

import "testing"

// sumSlice 返回所有元素之和。
func sumSlice(nums []int) int {
	// FIXME：遍历 nums 并累加每个值。
	return 0
}

func TestSumSlice(t *testing.T) {
	if got := sumSlice([]int{1, 2, 3, 4}); got != 10 {
		t.Errorf("want 10, got %d", got)
	}
}

func BenchmarkSumSlice(b *testing.B) {
	data := make([]int, 1000)
	for i := range data {
		data[i] = i
	}
	for b.Loop() {
		sumSlice(data)
	}
}
