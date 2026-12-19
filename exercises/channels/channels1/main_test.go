// channels1
// 缓冲通道 —— make(chan T, n) —— 最多可在没有就绪接收者的情况下保存 n 个值。
// 无缓冲通道会阻塞发送方直到有人接收，这会导致下面的单 goroutine 循环死锁。

// I AM NOT DONE
package main_test

import "testing"

// collect 把所有 vals 发送进一个通道，关闭它，然后再将其中的值全部取出。
func collect(vals []int) []int {
	// FIXME：把通道设为带缓冲的，容量为 len(vals)，这样循环中的发送
	// 就不会在没有并发接收者的情况下阻塞：
	//   ch := make(chan int, len(vals))
	ch := make(chan int) // 无缓冲 -> 在下面发送时会死锁
	for _, v := range vals {
		ch <- v
	}
	close(ch)

	out := make([]int, 0, len(vals))
	for v := range ch {
		out = append(out, v)
	}
	return out
}

func TestCollect(t *testing.T) {
	got := collect([]int{1, 2, 3})
	if len(got) != 3 || got[0] != 1 || got[1] != 2 || got[2] != 3 {
		t.Errorf("want [1 2 3], got %v", got)
	}
}
