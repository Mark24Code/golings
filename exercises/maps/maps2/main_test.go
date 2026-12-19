// maps2
// 用字面量初始化一个映射。
//
// 映射字面量在一个表达式中构建并填充映射：map[K]V{k: v, ...}。

// I AM NOT DONE
package main_test

import "testing"

// FIXME：返回一个 map[string]int 字面量，包含 John=30 和 Ana=21。
func ages() map[string]int {
	return map{}
}

func TestAges(t *testing.T) {
	m := ages()
	if m["John"] != 30 || m["Ana"] != 21 {
		t.Errorf("want John=30 Ana=21, got John=%d Ana=%d", m["John"], m["Ana"])
	}
}
