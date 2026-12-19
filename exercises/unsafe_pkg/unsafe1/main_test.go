// unsafe1
// unsafe.Offsetof(x.Field) 报告 Field 在其结构体内的字节偏移——
// 零运行时开销且无需反射的布局内省。

// I AM NOT DONE
package main_test

import (
	"testing"
	"unsafe"
)

type Record struct {
	A byte
	B int64
	C int32
}

// offsetOfC 必须返回字段 C 在 Record 中的字节偏移。
func offsetOfC() uintptr {
	// FIXME：用 unsafe.Offsetof(Record{}.C) 返回真实偏移，而不是这个占位值。
	return 0
}

func TestOffsetOfC(t *testing.T) {
	var r Record
	want := unsafe.Offsetof(r.C)
	if got := offsetOfC(); got != want {
		t.Errorf("want offset %d, got %d", want, got)
	}
}
