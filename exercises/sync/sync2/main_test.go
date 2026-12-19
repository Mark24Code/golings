// sync2
// sync.Once 恰好运行一次函数，即使从多个 goroutine 调用也是如此。

// I AM NOT DONE
package main_test

import (
	"sync"
	"testing"
)

// Config 惰性加载它的数据，但加载只能发生一次。
type Config struct {
	once  sync.Once
	loads int
}

func (c *Config) Load() {
	// FIXME：在 once.Do 内部运行函数体，让它恰好发生一次。
	c.loads++
}

func TestLoadOnce(t *testing.T) {
	c := &Config{}
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Load()
		}()
	}
	wg.Wait()
	if c.loads != 1 {
		t.Errorf("want loads==1, got %d", c.loads)
	}
}
