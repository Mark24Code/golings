// applied2 — 并发安全的存储
// 一次整合多个想法：用映射存储、用 sync.Mutex 保证安全、
// 用方法提供 API，并用哨兵错误处理键缺失的情况。
// 实现 Set。

// I AM NOT DONE
package main_test

import (
	"errors"
	"sync"
	"testing"
)

// ErrNotFound 在键不存在时由 Get 返回。
var ErrNotFound = errors.New("key not found")

// Store 是一个并发安全的 string->int 映射。
type Store struct {
	mu sync.Mutex
	m  map[string]int
}

func NewStore() *Store {
	return &Store{m: make(map[string]int)}
}

// Set 把 v 存到 key 下，对并发调用方是安全的。
func (s *Store) Set(key string, v int) {
	// FIXME：锁定互斥锁（并 defer 解锁），然后存储值。
}

// Get 返回 key 对应的值，若不存在则返回 ErrNotFound。
func (s *Store) Get(key string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.m[key]
	if !ok {
		return 0, ErrNotFound
	}
	return v, nil
}

func TestStoreConcurrent(t *testing.T) {
	s := NewStore()

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			s.Set("k", i)
		}(i)
	}
	wg.Wait()

	if _, err := s.Get("k"); err != nil {
		t.Errorf("expected k to be set, got %v", err)
	}
	if _, err := s.Get("missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("want ErrNotFound, got %v", err)
	}
}
