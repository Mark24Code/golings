// synctest2
// 在 synctest 气泡内，时间是虚拟的：当每个 goroutine（包括测试自己的）
// 都阻塞时，假时钟会跳到下一个定时器。所以一小时的 time.Sleep 瞬间完成——
// 但前提是测试 goroutine 真正阻塞等待它。不等待就读取时钟，时间不会流逝。

// I AM NOT DONE
package main_test

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestVirtualClock(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		done := make(chan struct{})
		go func() {
			time.Sleep(time.Hour)
			close(done)
		}()

		// FIXME：这里没有任何东西阻塞，所以气泡永远不会推进它的时钟，
		// elapsed 是 0。从通道接收——加上 `<-done`——这样两个 goroutine
		// 都阻塞，虚拟时间跳跃一小时，休眠者完成。
		if elapsed := time.Since(start); elapsed != time.Hour {
			t.Errorf("want exactly 1h of virtual time, got %v", elapsed)
		}
	})
}
