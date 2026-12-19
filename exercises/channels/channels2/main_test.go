// channels2
// 签名中的通道方向记录并强制了意图：
// chan<- T 是只发送，<-chan T 是只接收。

// I AM NOT DONE
package main_test

import (
	"sort"
	"testing"
)

// produce 向 out 发送 0..n-1，然后关闭它。out 是只发送的。
func produce(out chan<- int, n int) {
	for i := 0; i < n; i++ {
		out <- i
	}
	close(out)
}

// consume 从 in（只接收）读取所有内容并返回这些值。
func consume(in <-chan int) []int {
	var got []int
	// FIXME：遍历 in，把每个值追加到 got 中。
	return got
}

func TestProduceConsume(t *testing.T) {
	ch := make(chan int)
	go produce(ch, 5)

	got := consume(ch)
	sort.Ints(got)
	if len(got) != 5 || got[0] != 0 || got[4] != 4 {
		t.Errorf("want 0..4, got %v", got)
	}
}
