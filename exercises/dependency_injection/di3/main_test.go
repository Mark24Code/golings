// di3
// 构造函数注入：结构体持有依赖接口并委托给它。

// I AM NOT DONE
package main_test

import "testing"

// Store 抽象了被问候名字的记录位置。
type Store interface {
	Save(name string)
	Count() int
}

// Greeter 依赖一个 Store，在构建 Greeter 时注入。
type Greeter struct {
	store Store
}

// Greet 将名字记录到 store 中并返回 "Hi, <name>"。
func (g Greeter) Greet(name string) string {
	// FIXME：通过注入的 store 记录名字，然后返回问候语。
	return ""
}

// memStore 是 Store 的内存测试替身。
type memStore struct{ names []string }

func (m *memStore) Save(name string) { m.names = append(m.names, name) }
func (m *memStore) Count() int       { return len(m.names) }

func TestGreeterUsesStore(t *testing.T) {
	store := &memStore{}
	g := Greeter{store: store}
	if got := g.Greet("Go"); got != "Hi, Go" {
		t.Errorf("want %q, got %q", "Hi, Go", got)
	}
	if store.Count() != 1 {
		t.Errorf("want 1 saved name, got %d", store.Count())
	}
}
