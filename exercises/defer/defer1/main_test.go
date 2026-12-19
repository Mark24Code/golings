// defer1
// 被推迟的调用在周围函数返回时按 LIFO 顺序运行
// （最后推迟的最先运行）。使用命名返回值时，defer 甚至可以
// 塑造返回的结果。

// I AM NOT DONE
package main_test

import "testing"

// order 记录被推迟的调用运行的顺序。依次推迟追加 1、2、3；
// 因为 defer 是 LIFO 的，seq 最终必须是 [3, 2, 1]。
func order() (seq []int) {
	// FIXME：推迟三次 append，分别追加 1、2、3 —— LIFO 会让它们逆序运行。
	return
}

func TestDeferOrder(t *testing.T) {
	got := order()
	want := []int{3, 2, 1}
	if len(got) != len(want) || got[0] != 3 || got[1] != 2 || got[2] != 1 {
		t.Errorf("want %v, got %v", want, got)
	}
}
