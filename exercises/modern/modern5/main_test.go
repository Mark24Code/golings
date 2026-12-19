// modern5
// Go 1.22 改变了 for 循环语义：每次迭代都会声明新的循环变量，而不是在整个循环中
// 复用一个。因此循环内创建的闭包和指针会捕获各自的值——经典的
// “所有 goroutine 都看到最后一个元素”的 bug 消失了，但仅当变量确实
// 由循环声明时才成立。

// I AM NOT DONE
package main_test

import (
	"slices"
	"testing"
)

// labelers 为每个元素返回一个闭包，每个闭包报告各自的元素。
func labelers(items []string) []func() string {
	var fns []func() string
	// FIXME：`item` 被提升到循环外，并且仅通过 `=` 赋值，所以
	// 只有一个变量由所有闭包共享——1.22 之前的形式。
	// 让循环用 `:=` 声明它，使每次迭代都有自己的变量。
	var item string
	for _, item = range items {
		fns = append(fns, func() string { return item })
	}
	return fns
}

func TestLabelers(t *testing.T) {
	var got []string
	for _, fn := range labelers([]string{"alpha", "beta", "gamma"}) {
		got = append(got, fn())
	}
	want := []string{"alpha", "beta", "gamma"}
	if !slices.Equal(got, want) {
		t.Errorf("want %v, got %v", want, got)
	}
}
