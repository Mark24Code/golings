// concurrent2
// 让测试通过！
//
// 从多个 goroutine 安全地递增计数器。

// I AM NOT DONE
package main_test

import (
	"sync"
	"testing"
)

func TestCounter(t *testing.T) {
	counter := updateCounter()
	if counter != 100 {
		t.Errorf("Counter should be 100, but got %d", counter)
	}
}

func updateCounter() int {
	var counter int
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter++ // 很多 goroutine 都试图更新计数器？我们需要在这里加点保护！
		}()
	}
	wg.Wait()
	return counter
}
