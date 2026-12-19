// concpat1 — worker 池
// 固定数量的一组 worker goroutine 从一个通道拉取任务，并把结果推到另一个通道。
// 实现 worker，让池产出每一个结果。

// I AM NOT DONE
package main_test

import (
	"sort"
	"sync"
	"testing"
)

// square 是一个 worker：它读取任务，并把每个任务的平方发送到 results。
func square(jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	// FIXME：遍历 jobs 通道，并把每个平方发送到 results。
	_ = jobs
}

// runPool 让 `workers` 个求平方者处理 inputs，并返回排序后的结果。
func runPool(workers int, inputs []int) []int {
	jobs := make(chan int)
	results := make(chan int, len(inputs))
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go square(jobs, results, &wg)
	}

	go func() {
		for _, n := range inputs {
			jobs <- n
		}
		close(jobs)
	}()

	wg.Wait()
	close(results)

	out := make([]int, 0, len(inputs))
	for r := range results {
		out = append(out, r)
	}
	sort.Ints(out)
	return out
}

func TestWorkerPool(t *testing.T) {
	got := runPool(3, []int{1, 2, 3, 4, 5})
	want := []int{1, 4, 9, 16, 25}
	if len(got) != len(want) {
		t.Fatalf("want %v, got %v", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("at %d: want %d, got %d", i, want[i], got[i])
		}
	}
}
