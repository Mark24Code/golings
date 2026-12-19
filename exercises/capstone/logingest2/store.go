// logingest2
// 第二阶段是存储。服务会同时接受来自许多连接的事件，因此存放事件的组件
// 必须能承受并发使用：一个 goroutine 追加时另一个 goroutine 读取不能破坏
// map，而且不能把存储仍在修改的切片交给读取方。

// I AM NOT DONE
package logingest

import (
	"sync"
)

// Store 按 source 分组保存事件。它可以安全地并发使用。
//
// 零值不可用；请调用 NewStore。
type Store struct {
	mu     sync.RWMutex
	events map[string][]Event
}

// NewStore 返回一个空的、可直接使用的 Store。
func NewStore() *Store {
	return &Store{events: make(map[string][]Event)}
}

// Add 校验 e 并将其追加到 e.Source 对应的事件中。当 e 格式错误时，它原样
// 返回校验错误，因此调用方仍然可以用 errors.Is(err, ErrInvalidEvent) 匹配。
func (s *Store) Add(e Event) error {
	// FIXME：这里有三处错误。
	//
	//  1. e 从未被校验。调用 e.Validate() 并返回其错误。
	//  2. 写入 map 时没有持有 s.mu。获取写锁并用 defer 释放。
	//  3. 实际上什么都没有追加。
	//
	// 两个 goroutine 同时写入 map 不是可以侥幸逃过的竞争——运行时会检测到
	// 它并终止程序。
	return nil
}

// BySource 返回为 source 记录的事件，最早的在前。当 source 未知时，它返回
// 空切片而不是 nil。
func (s *Store) BySource(source string) []Event {
	// FIXME：这里有两处错误。
	//
	//  1. 读取 map 时没有持有 s.mu。获取*读*锁——许多读取方可以同时持有
	//     它，这正是 RWMutex 的意义。
	//  2. 返回 s.events[source] 会把存储自己的底层数组交给调用方。之后的
	//     Add 可能覆盖调用方持有的内容，而且调用方可以从外部修改存储。
	//     返回一个副本。
	//
	// slices.Clone 就是你想要的复制方式。记得导入 "slices"。
	return s.events[source]
}

// Len 报告所有 source 中的事件总数。
func (s *Store) Len() int {
	// FIXME：又没有加锁，而且它总是报告零。获取读锁并对所有值求和 len()。
	return 0
}
