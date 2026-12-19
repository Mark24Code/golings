## logingest4 — 工作池，以及 Close 的两个部分

```go
func NewPool(store *Store, workers int) *Pool {
	p := &Pool{store: store, events: make(chan Event, workers)}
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

func (p *Pool) Submit(e Event) { p.events <- e }

func (p *Pool) Close() {
	close(p.events)
	p.wg.Wait()
}

func (p *Pool) Rejected() int64 { return p.rejected.Load() }
```

**为什么可行**

- 通道上的 `for e := range ch` 在通道关闭并排空后**会自行结束**。这就是整个停机协议——不需要 quit 通道，不需要哨兵值，也不需要记录预期事件数量的计数器。
- 固定的 `workers` 数量正是工作池的意义。每个请求生成一个 goroutine 在流量高峰到来前都能正常工作，而高峰到来时你会拥有一百万个 goroutine 和耗尽的内存。在这里，高峰会改为阻塞生产者。
- 缓冲区让生产者有一点提前运行的空间，但它是有界的，因此持续过载仍会向调用方施加回压，而不是无限制地排队。背压是特性。
- `sync.WaitGroup.Go`（Go 1.25）取代了 `wg.Add(1)` / `defer wg.Done()` 这对写法。旧写法仍然正确；新写法不可能写错。

**关键细节：**`Close` 有两个部分，二者缺一不可。`close(p.events)` 是结束每个 worker 的 `range` 的东西——漏掉它，`Wait` 就会永远阻塞，空闲 worker 测试会用显式超时而不是让整个测试套件挂起的方式捕获它。`p.wg.Wait()` 是让 `Close` 成为屏障的东西——漏掉*它*，`Close` 会在 worker 仍在写入时就返回，于是调用方读取到半满的存储，并且每次运行都会得到不同的答案。第二个 bug 更棘手：它通常在本地通过，却在 CI 中失败。

**关键细节：**关闭通道是*发送方*的职责，而且只能关闭一次。worker 绝不能关闭 `p.events`，并且 `Close` 不能被调用两次——第二次 `close` 会以 "close of closed channel" panic。这就是为什么 `Close` 的文档写明“在最后一次 Submit 之后恰好调用一次”，而不是把它做成幂等的：这一纪律属于调用点，那里程序知道最后一个事件何时提交完毕。

**关键细节：**拒绝计数器使用 `atomic.Int64`，而不是互斥锁。每个 worker 都会递增它，而只有一个读取方读取它——这是原子类型确实比锁更简单的唯一场景。注意它是结构体的字段而不是指针：`atomic.Int64` 有自己的方法且不能被复制，这也是 `NewPool` 返回 `*Pool` 的另一个原因。

**参考资料**

- Go blog — Go Concurrency Patterns: Pipelines: https://go.dev/blog/pipelines
- pkg.go.dev — sync.WaitGroup.Go: https://pkg.go.dev/sync#WaitGroup.Go
- pkg.go.dev — sync/atomic.Int64: https://pkg.go.dev/sync/atomic#Int64
- Go spec — close: https://go.dev/ref/spec#Close
