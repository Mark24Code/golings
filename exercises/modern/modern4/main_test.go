// modern4
// Go 1.25：WaitGroup.Go(f) 在它自己的 goroutine 中启动 f，并为你处理
// Add(1) 和 Done()。它取代了经典——且容易写错——的
// wg.Add(1); go func() { defer wg.Done(); ... }() 舞步。

// I AM NOT DONE
package main_test

import (
	"sync"
	"sync/atomic"
	"testing"
)

// sumParallel 从各自的 goroutine 累加每个数字，然后等待它们全部完成。
func sumParallel(nums []int) int64 {
	var wg sync.WaitGroup
	var total atomic.Int64
	for _, n := range nums {
		// FIXME：改用 wg.Go(func() { ... }) 启动工作，而不是裸 `go`。
		// 按当前写法没有任何地方调用 wg.Add，所以 wg.Wait() 在 goroutine
		// 运行之前就返回了，total 被过早读取。
		go func() {
			total.Add(int64(n))
		}()
	}
	wg.Wait()
	return total.Load()
}

func TestSumParallel(t *testing.T) {
	if got := sumParallel([]int{1, 2, 3, 4, 5}); got != 15 {
		t.Errorf("want 15, got %d", got)
	}
}
