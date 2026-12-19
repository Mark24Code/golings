// safety1
// 跨 goroutine 共享的值需要同步。sync.RWMutex 允许多个并发读者（RLock），
// 但写者独占（Lock）——非常适合读多写少的状态。完全没有锁时，并发访问就是
// 数据竞态。

// I AM NOT DONE
package main_test

import (
	"sync"
	"testing"
)

// Counter 会被多个 goroutine 同时递增和读取。
type Counter struct {
	// FIXME：添加一个 sync.RWMutex 字段，并用 Lock/Unlock 保护 Inc，
	// 用 RLock/RUnlock 保护 Value。没有它，`go test -race` 会报告数据竞态，
	// 最终计数也会出错。
	n int
}

func (c *Counter) Inc() {
	c.n++
}

func (c *Counter) Value() int {
	return c.n
}

func TestCounter(t *testing.T) {
	c := &Counter{}
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			c.Inc()
			_ = c.Value()
		})
	}
	wg.Wait()
	if c.Value() != 100 {
		t.Errorf("want 100, got %d", c.Value())
	}
}
