// generics2
// 约束泛型，使其能对任意数值类型的数字求和。
//
// 类型约束列出了参数可以接受的类型；泛型函数随后对其中每个类型
// 都有效，同时保持相同的函数体。

// I AM NOT DONE
package main_test

import "testing"

// FIXME：让 Number 同时允许整数和浮点数，然后为 addNumbers 添加
// 受 Number 约束的类型参数 T 以及返回类型。
type Number interface {
	int
}

func addNumbers(n1, n2 T) {
	return n1 + n2
}

func TestAddNumbers(t *testing.T) {
	if got := addNumbers(1, 2); got != 3 {
		t.Errorf("want 3, got %v", got)
	}
	if got := addNumbers(1.5, 2.5); got != 4.0 {
		t.Errorf("want 4, got %v", got)
	}
}
