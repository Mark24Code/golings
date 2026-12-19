// unsafe2
// unsafe.String(ptr, len) 构建一个共享 []byte 底层数组的字符串——热路径上的
// 零拷贝转换，与会分配并复制的 string(b) 不同。之后绝不能修改这些字节。

// I AM NOT DONE
package main_test

import (
	"testing"
	"unsafe"
)

// bytesToString 在不复制的情况下把 b 转换为字符串——结果必须共享 b 的
// 底层数组。
func bytesToString(b []byte) string {
	// FIXME：string(b) 会分配并复制。使用
	// unsafe.String(unsafe.SliceData(b), len(b))，让字符串共享 b 的底层数组
	// （真正的零拷贝转换）。
	return string(b)
}

func TestBytesToStringZeroCopy(t *testing.T) {
	b := []byte("payload")
	s := bytesToString(b)
	if s != "payload" {
		t.Fatalf("want payload, got %q", s)
	}
	if unsafe.StringData(s) != unsafe.SliceData(b) {
		t.Error("expected a zero-copy conversion sharing b's backing array")
	}
}
