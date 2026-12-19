// mapspkg2
// maps.DeleteFunc(m, pred)（Go 1.21）以单趟删除 pred(k, v) 为
// 真的每个条目——不再需要先收集键再删除的两步做法。

// I AM NOT DONE
package main_test

import "testing"

// dropExpired 删除每个值（TTL）<= 0 的条目。
func dropExpired(m map[string]int) {
	// FIXME：这里收集了要删除的键但从未删除它们。用一个调用替换
	// 整个循环（添加 import "maps"）：
	//   maps.DeleteFunc(m, func(k string, v int) bool { return v <= 0 })
	var expired []string
	for k, v := range m {
		if v <= 0 {
			expired = append(expired, k)
		}
	}
	_ = expired
}

func TestDropExpired(t *testing.T) {
	m := map[string]int{"a": 5, "b": 0, "c": 3, "d": -1}
	dropExpired(m)
	want := map[string]int{"a": 5, "c": 3}
	if len(m) != len(want) {
		t.Fatalf("want %v, got %v", want, m)
	}
	for k, v := range want {
		if m[k] != v {
			t.Errorf("want %v, got %v", want, m)
		}
	}
}
