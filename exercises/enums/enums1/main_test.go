// enums1
// Go 没有 enum 关键字；惯用法是一个具名整数类型加上使用 iota 的 const 块，
// 它会为连续的常量生成数值 0, 1, 2, ...。

// I AM NOT DONE
package main_test

import "testing"

type Weekday int

// FIXME：列出剩余的星期几 — 在第一个 = iota 之后，每一行会自动递增。
const (
	Sunday Weekday = iota
)

func TestWeekdayValues(t *testing.T) {
	if Sunday != 0 {
		t.Errorf("Sunday = %d, want 0", Sunday)
	}
	if Monday != 1 {
		t.Errorf("Monday = %d, want 1", Monday)
	}
	if Saturday != 6 {
		t.Errorf("Saturday = %d, want 6", Saturday)
	}
}
