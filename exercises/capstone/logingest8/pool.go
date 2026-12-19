// 从前面的阶段沿用，已经解答完成。请阅读，不要修改。
package logingest

import (
	"sync"
	"sync/atomic"
)

// Pool 将事件分发给固定数量的 worker，每个 worker 都写入同一个 Store。
// 可以同时从多个 goroutine 安全地调用 Submit。
//
// 零值不可用；请调用 NewPool。
type Pool struct {
	store    *Store
	events   chan Event
	wg       sync.WaitGroup
	rejected atomic.Int64
}

// NewPool 返回一个 Pool，其中 workers 个 goroutine 已经在运行，每个都在
// 排空共享通道，直到它被关闭。
func NewPool(store *Store, workers int) *Pool {
	p := &Pool{
		store:  store,
		events: make(chan Event, workers),
	}
	for range workers {
		p.wg.Go(func() {
			for e := range p.events {
				if err := p.store.Add(e); err != nil {
					p.rejected.Add(1)
				}
			}
		})
	}
	return p
}

// Submit 将 e 交给工作池，在所有 worker 都忙且缓冲区已满时阻塞。
func (p *Pool) Submit(e Event) {
	p.events <- e
}

// Close 停止工作池，并等待 worker 排空已提交的内容。
func (p *Pool) Close() {
	close(p.events)
	p.wg.Wait()
}

// Rejected 报告有多少个已提交事件未通过校验。
func (p *Pool) Rejected() int64 {
	return p.rejected.Load()
}
