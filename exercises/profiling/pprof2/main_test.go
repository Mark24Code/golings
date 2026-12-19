// pprof2
// runtime.ReadMemStats 会填充一个堆的 MemStats 快照。要测量一段代码
// 驻留了多少内存，就在前后分别读取统计值 —— 并先调用 runtime.GC()，
// 这样之前已释放的垃圾就不会被计入。

// I AM NOT DONE
package main_test

import (
	"runtime"
	"testing"
)

// retainedBytes 报告 alloc() 的结果保持存活的堆字节数。
func retainedBytes(alloc func() any) int64 {
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)

	keep := alloc()

	runtime.GC()
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(keep)

	// FIXME：返回带符号的堆增长量：int64(after.HeapAlloc) - int64(before.HeapAlloc)。
	// 这两个字段都是 uint64，所以直接相减可能回绕成一个巨大的正数。
	// 目前它返回 0，因此测试看到没有分配。
	return 0
}

func TestRetainedBytes(t *testing.T) {
	got := retainedBytes(func() any { return make([]byte, 1<<20) }) // 1 MiB

	const (
		want  = int64(1) << 20
		lower = want * 9 / 10
		upper = want * 2
	)
	// 差值是一个近似值，因为后台垃圾会在两次快照之间改变基线，
	// 所以精确的字节数会不稳定；上界还能捕获回绕成负数的差值。
	if got < lower || got > upper {
		t.Errorf("got %d bytes, want in range [%d, %d]", got, lower, upper)
	}
}
