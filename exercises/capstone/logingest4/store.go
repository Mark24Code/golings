// 从前面的阶段沿用，已经解答完成。请阅读，不要修改。
package logingest

import (
	"slices"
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

// Add 校验 e 并将其追加到 e.Source 对应的事件中。
func (s *Store) Add(e Event) error {
	if err := e.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events[e.Source] = append(s.events[e.Source], e)
	return nil
}

// BySource 返回为 source 记录的事件副本，最早的在前。
func (s *Store) BySource(source string) []Event {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if got := s.events[source]; got != nil {
		return slices.Clone(got)
	}
	return []Event{}
}

// Len 报告所有 source 中的事件总数。
func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	n := 0
	for _, evs := range s.events {
		n += len(evs)
	}
	return n
}
