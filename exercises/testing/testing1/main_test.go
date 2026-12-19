// testing1
// 让测试运行起来！
//
// `go test` 只运行形如 TestXxx(t *testing.T) 的函数。
// 这个函数名字正确，但参数类型不对。

// I AM NOT DONE
package main_test

import "testing"

func double(n int) int {
	return n * 2
}

func TestDouble(t testing.T) {
	if got := double(4); got != 8 {
		t.Errorf("double(4) = %d, want 8", got)
	}
}
