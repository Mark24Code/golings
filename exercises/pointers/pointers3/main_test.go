// pointers3
// 值参数收到的是副本，所以修改不会传到调用者。
// 只有指针参数能修改调用者的数据。让 incPointer 正常工作
// （从调用者的角度看，incValue 故意是个空操作）。

// I AM NOT DONE
package main_test

import "testing"

type Counter struct {
	N int
}

// incValue 接收一个副本——在这里自增绝对不能影响调用者。
func incValue(c Counter) {
	c.N++
}

// incPointer 接收一个指针——在这里自增必须影响调用者。
func incPointer(c *Counter) {
	// FIXME：通过指针增加 N，让调用者看到变化。
}

func TestValueVsPointer(t *testing.T) {
	c := Counter{N: 0}

	incValue(c)
	if c.N != 0 {
		t.Errorf("value parameter should not mutate caller; got %d", c.N)
	}

	incPointer(&c)
	if c.N != 1 {
		t.Errorf("pointer should mutate caller; want 1, got %d", c.N)
	}
}
