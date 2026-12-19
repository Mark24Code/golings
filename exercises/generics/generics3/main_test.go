// generics3
// 构建一个泛型数据结构：适用于任意元素类型的 Stack[T]。

// I AM NOT DONE
package main_test

import "testing"

// Stack 是任意类型 T 的后进先出栈。
type Stack[T any] struct {
	items []T
}

// Push 将 x 添加到栈顶。
func (s *Stack[T]) Push(x T) {
	// FIXME：将 x 添加到底层切片中。
}

// Pop 移除并返回栈顶元素。当栈为空时 bool 为 false
// （且 T 为其零值）。
func (s *Stack[T]) Pop() (T, bool) {
	// FIXME：处理空栈情况（零值，false）；否则移除并返回栈顶元素。
	var zero T
	return zero, false
}

// Len 报告栈中有多少个元素。
func (s *Stack[T]) Len() int { return len(s.items) }

func TestStackLIFO(t *testing.T) {
	var s Stack[int]
	s.Push(1)
	s.Push(2)
	s.Push(3)
	if s.Len() != 3 {
		t.Fatalf("want len 3, got %d", s.Len())
	}
	for _, want := range []int{3, 2, 1} {
		got, ok := s.Pop()
		if !ok || got != want {
			t.Fatalf("want (%d, true), got (%d, %v)", want, got, ok)
		}
	}
	if _, ok := s.Pop(); ok {
		t.Error("popping an empty stack should return false")
	}
}

func TestStackString(t *testing.T) {
	var s Stack[string]
	s.Push("go")
	if got, ok := s.Pop(); !ok || got != "go" {
		t.Errorf("want (\"go\", true), got (%q, %v)", got, ok)
	}
}
