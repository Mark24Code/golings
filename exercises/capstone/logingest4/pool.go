// logingest4
// 第四阶段在处理器和存储之间放入一个工作池。摄取操作不应阻塞在存储上，
// 突发的连接也不应变成一大群 goroutine——让固定数量的 worker 排空同一个
// 通道，反而会给你带来背压。

// I AM NOT DONE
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
		store: store,
		// 一个小的缓冲区让生产者可以领先 worker 一些，而不必在每次发送时
		// 都阻塞。
		events: make(chan Event, workers),
	}
	// FIXME：启动 `workers` 个 goroutine。每一个都在 p.events 上 range，
	// 并对每个事件调用 p.store.Add，被拒绝的事件用 p.rejected.Add(1) 计数。
	// 使用 p.wg 跟踪它们，以便 Close 可以等待：
	//
	//	for range workers {
	//		p.wg.Go(func() { ... })
	//	}
	//
	// sync.WaitGroup.Go（Go 1.25）会为你完成 Add(1)/defer Done() 的配对。
	// 目前没有任何 worker，因此什么也不会被存储。
	return p
}

// Submit 将 e 交给工作池。当所有 worker 都忙且缓冲区已满时它会阻塞，这正是
// 防止突发请求变成无界内存的背压。
func (p *Pool) Submit(e Event) {
	// FIXME：在 p.events 上发送 e。
	// 目前事件会被直接丢弃。
}

// Close 停止工作池，并等待 worker 完成已经提交的事件。它必须在最后一次
// Submit 之后恰好调用一次。
func (p *Pool) Close() {
	// FIXME：关闭 p.events，然后调用 p.wg.Wait()。
	//
	// 顺序很重要，配对也一样。关闭通道是结束每个 worker 的 `range` 的东西；
	// 不关闭它，Wait 会永远阻塞。等待是让 Close 成为真正屏障的东西；不等待，
	// Close 会在事件仍在处理中时返回，调用方读取到半满的存储。
}

// Rejected 报告有多少个已提交事件未通过校验。
func (p *Pool) Rejected() int64 {
	// FIXME：返回 p.rejected.Load()。
	//
	// 使用 atomic.Int64 而不是带互斥锁的普通 int64：每个 worker 都会递增它，
	// 而计数器正是原子类型比锁更简单的唯一场景。
	return 0
}
