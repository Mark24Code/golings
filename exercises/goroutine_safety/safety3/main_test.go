// safety3
// 通道所有权：拥有（OWNS）通道的 goroutine 关闭它——恰好一次。
// 消费者绝不能关闭一个它只从中接收的通道。多个工人各自关闭同一个通道
// 会以 "close of closed channel" 引发 panic。

// I AM NOT DONE
package main_test

import (
	"sync"
	"sync/atomic"
	"testing"
)

// drain 填充一个通道，关闭它一次（作为所有者），然后把值分发给三个
// 工人 goroutine 求和。
func drain(nums []int) int64 {
	ch := make(chan int, len(nums))
	for _, n := range nums {
		ch <- n
	}
	close(ch) // 所有者在最后一次发送之后关闭通道，仅一次

	var total atomic.Int64
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(func() {
			for v := range ch {
				total.Add(int64(v))
			}
			// FIXME：工人只是从 ch 接收——它不拥有 ch，也绝不能关闭它。
			// 三个工人各自调用 close 时，第二个会以
			// "close of closed channel" 引发 panic。删掉这一行；
			// 所有者已经在上面关闭了 ch。
			close(ch)
		})
	}
	wg.Wait()
	return total.Load()
}

func TestDrain(t *testing.T) {
	if got := drain([]int{1, 2, 3, 4, 5}); got != 15 {
		t.Errorf("want 15, got %d", got)
	}
}
