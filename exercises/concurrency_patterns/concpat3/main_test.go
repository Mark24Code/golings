// concpat3 — 流水线
// 流水线串联起由通道连接的各个阶段：每个阶段从上一阶段读取，并向下一阶段发送。
// 实现 `double` 阶段。

// I AM NOT DONE
package main_test

import (
	"testing"
)

// generate 在通道上发出 nums，然后关闭它。
func generate(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		for _, n := range nums {
			out <- n
		}
		close(out)
	}()
	return out
}

// double 从 in 读取，并发出每个值乘以二的结果，当 in 耗尽时关闭 out。
func double(in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		// FIXME：遍历输入，发送每个翻倍后的值，然后在循环结束后关闭 out。
		close(out)
	}()
	return out
}

func TestPipeline(t *testing.T) {
	var got []int
	for v := range double(generate(1, 2, 3)) {
		got = append(got, v)
	}

	want := []int{2, 4, 6}
	if len(got) != len(want) {
		t.Fatalf("want %v, got %v", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("at %d: want %d, got %d", i, want[i], got[i])
		}
	}
}
