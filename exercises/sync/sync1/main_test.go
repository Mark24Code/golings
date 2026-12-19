// sync1
// sync.Mutex 保护共享状态，使并发的 goroutine 不会产生竞态。
// 用 `go test -race` 运行，看看未同步的版本被标记出来。

// I AM NOT DONE
package main_test

import (
	"sync"
	"testing"
)

// Counter 被并发递增，必须保持正确。
type Counter struct {
	mu sync.Mutex
	n  int
}

func (c *Counter) Inc() {
	// FIXME：在访问 n 之前获取锁，之后释放（defer）。
	c.n++
}

func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

func TestConcurrentInc(t *testing.T) {
	c := &Counter{}
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Inc()
		}()
	}
	wg.Wait()
	if got := c.Value(); got != 1000 {
		t.Errorf("want 1000, got %d", got)
	}
}
