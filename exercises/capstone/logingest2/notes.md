## logingest2 — RWMutex，以及为什么返回副本

```go
func (s *Store) Add(e Event) error {
	if err := e.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events[e.Source] = append(s.events[e.Source], e)
	return nil
}

func (s *Store) BySource(source string) []Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if got := s.events[source]; got != nil {
		return slices.Clone(got)
	}
	return []Event{}
}

func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	n := 0
	for _, evs := range s.events {
		n += len(evs)
	}
	return n
}
```

**为什么可行**

- `sync.RWMutex` 把锁分成两半。`Lock` 对写入方是独占的；`RLock` 允许任意数量的读取方同时进入。读取远多于写入的存储——大多数存储都是如此——通过这种拆分可以获得真正的并发，而普通的 `sync.Mutex` 会把每个读取方串行化。
- 在 `Lock` 下一行写 `defer s.mu.Unlock()` 是值得养成的习惯。六个月后添加的提前 `return` 不会忘记解锁。
- 校验发生在加锁**之前**。拒绝一个坏事件从来不需要访问 map，而在不需要锁的工作期间一直持锁正是争用的起点。
- 原样返回校验错误，而不是再次包装它，这样第三阶段的 HTTP 处理器仍然可以使用 `errors.Is(err, ErrInvalidEvent)` 进行判断。

**关键细节：**`slices.Clone` 不是装饰。`s.events[source]` 是一个指向存储自身底层数组的切片头——把它交出去，调用方就能在未持有锁的情况下直接写入你 map 中的数据，而且存储之后的 `append` 可能覆盖调用方仍在读取的内容。锁只在你持有时保护 map；切片会逃出锁的保护。返回时复制一份。

**关键细节：**对于未知的 source，`BySource` 返回 `[]Event{}` 而不是 nil 切片。两者长度都为零，都可以正常 range，但第三阶段会把它序列化为 JSON——`nil` 会变成 `null`，而空切片会变成 `[]`。执行 `data.forEach(...)` 的客户端会在前者上出错，而不会在后者上出错。

**关键细节：**并发的*map 写入*并不是竞态检测器可能漏掉的细微竞争。Go 运行时直接检查它们，并以 `fatal error: concurrent map writes` 终止进程——不可恢复，没有可供 defer 处理的 panic。用 `-race` 运行并发测试，你就会看到它。

**参考资料**

- pkg.go.dev — sync.RWMutex: https://pkg.go.dev/sync#RWMutex
- pkg.go.dev — slices.Clone: https://pkg.go.dev/slices#Clone
- Go blog — Introducing the Go Race Detector: https://go.dev/blog/race-detector
