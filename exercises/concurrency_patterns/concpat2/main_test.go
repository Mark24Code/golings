// concpat2 — fan-in
// Fan-in 把来自多个输入通道的值合并到一个输出通道。
// 实现 merge，让它把每个输入复制到 out，并在完成后关闭 out。

// I AM NOT DONE
package main_test

import (
	"sort"
	"sync"
	"testing"
)

// merge 把多个通道扇入到一个通道，在所有输入都排空后关闭结果通道。
func merge(chans ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup

	// FIXME：通过各自的 goroutine 把每个输入通道扇入到 out；所有输入完成后关闭 out。

	return out
}

// gen 返回一个发出 vals 的带缓冲通道，且已关闭。
func gen(vals ...int) <-chan int {
	ch := make(chan int, len(vals))
	for _, v := range vals {
		ch <- v
	}
	close(ch)
	return ch
}

func TestFanIn(t *testing.T) {
	var got []int
	for v := range merge(gen(1, 2, 3), gen(4, 5)) {
		got = append(got, v)
	}
	sort.Ints(got)

	want := []int{1, 2, 3, 4, 5}
	if len(got) != len(want) {
		t.Fatalf("want %v, got %v", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("at %d: want %d, got %d", i, want[i], got[i])
		}
	}
}
