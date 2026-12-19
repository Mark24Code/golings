// pointers1
// 指针保存一个值的地址。&x 取得地址；*p 读取或
// 写入该地址上的值。通过指针修改调用者的 int。

// I AM NOT DONE
package main_test

import "testing"

// double 将 p 指向的值原地乘以 2。
func double(p *int) {
	// FIXME：通过指针写入以改变调用者的值。
}

func TestDouble(t *testing.T) {
	n := 21
	double(&n)
	if n != 42 {
		t.Errorf("want 42, got %d", n)
	}
}
