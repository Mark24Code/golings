// safety2
// sync.Map 是一个为稳定键和大量读取而构建的并发映射。它的 Store/Load 方法
// 可以安全地同时使用——普通映射不行，对它的并发写入会以
// "fatal error: concurrent map writes" 崩溃。

// I AM NOT DONE
package main_test

import (
	"strconv"
	"sync"
	"testing"
)

// Registry 将处理程序名称映射到 id，在启动时被并发填充。
type Registry struct {
	// FIXME：普通映射不适合并发写入。把 m 换成 sync.Map，并重写 Set/Get，
	// 改用 m.Store 和 m.Load（Load 返回 (any, bool)，所以要把值类型断言为 int）。
	m map[string]int
}

func NewRegistry() *Registry {
	return &Registry{m: map[string]int{}}
}

func (r *Registry) Set(name string, id int) {
	r.m[name] = id
}

func (r *Registry) Get(name string) (int, bool) {
	v, ok := r.m[name]
	return v, ok
}

func TestRegistry(t *testing.T) {
	r := NewRegistry()
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() {
			r.Set(strconv.Itoa(i), i)
		})
	}
	wg.Wait()
	if v, ok := r.Get("7"); !ok || v != 7 {
		t.Errorf("want 7,true; got %d,%v", v, ok)
	}
}
