// sync3
// sync/atomic 提供对整数的无锁原子操作——对于简单的计数器来说
// 比互斥锁更便宜。用 `go test -race` 运行以捕获这个 bug。

// I AM NOT DONE
package main_test

import (
	"sync"
	"sync/atomic"
	"testing"
)

// countHits 从 n 个 goroutine 递增一个共享计数器并返回总数。
func countHits(n int) int64 {
	var hits int64
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// FIXME：用原子操作递增，而不是普通的 ++（sync/atomic）。
			hits++
		}()
	}
	wg.Wait()
	return atomic.LoadInt64(&hits)
}

func TestCountHits(t *testing.T) {
	if got := countHits(1000); got != 1000 {
		t.Errorf("want 1000, got %d", got)
	}
}
