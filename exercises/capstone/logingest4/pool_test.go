package logingest

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func poolEvent(source, msg string) Event {
	return Event{
		Source:  source,
		Level:   "info",
		Message: msg,
		At:      time.Date(2026, 8, 7, 12, 0, 0, 0, time.UTC),
	}
}

// Close 是一个屏障：在它之前提交的所有内容，在它之后都必须已经在存储中。
// 忘记 Wait 的 Close 会在这里间歇性失败，这正是为什么要在 Close 返回后立即
// 检查计数。
func TestPoolStoresEverythingSubmittedBeforeClose(t *testing.T) {
	store := NewStore()
	p := NewPool(store, 4)

	const n = 200
	for i := range n {
		p.Submit(poolEvent("api", fmt.Sprintf("msg %d", i)))
	}
	p.Close()

	if got := store.Len(); got != n {
		t.Errorf("store.Len() = %d, want %d", got, n)
	}
	if got := p.Rejected(); got != 0 {
		t.Errorf("Rejected() = %d, want 0", got)
	}
}

// 无效事件会被计数而不是存储，并且绝不能导致 worker 终止。
func TestPoolCountsRejectedEvents(t *testing.T) {
	store := NewStore()
	p := NewPool(store, 2)

	p.Submit(poolEvent("api", "good"))
	p.Submit(poolEvent("", "no source"))
	p.Submit(poolEvent("api", "still good"))
	p.Close()

	if got := store.Len(); got != 2 {
		t.Errorf("store.Len() = %d, want 2", got)
	}
	if got := p.Rejected(); got != 1 {
		t.Errorf("Rejected() = %d, want 1", got)
	}
}

// Submit 会同时从多个 goroutine 调用，HTTP 处理器正是这样使用它的。用
// -race 运行。
func TestPoolAcceptsConcurrentSubmits(t *testing.T) {
	store := NewStore()
	p := NewPool(store, 4)

	const producers, each = 8, 25
	var wg sync.WaitGroup
	for prod := range producers {
		wg.Go(func() {
			for i := range each {
				p.Submit(poolEvent(fmt.Sprintf("src-%d", prod), fmt.Sprintf("msg %d", i)))
			}
		})
	}
	wg.Wait()
	p.Close()

	if got := store.Len(); got != producers*each {
		t.Errorf("store.Len() = %d, want %d", got, producers*each)
	}
}

// worker 数量多于事件数量的工作池也必须能够终止。这个测试捕获的是从不关闭
// 通道的 Close：worker 永远阻塞在空的 range 上，Wait 死锁。
func TestPoolCloseTerminatesWithIdleWorkers(t *testing.T) {
	store := NewStore()
	p := NewPool(store, 8)
	p.Submit(poolEvent("api", "only one"))

	done := make(chan struct{})
	go func() {
		p.Close()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Close did not return: the events channel is never closed, so the workers never finish")
	}

	if got := store.Len(); got != 1 {
		t.Errorf("store.Len() = %d, want 1", got)
	}
}
