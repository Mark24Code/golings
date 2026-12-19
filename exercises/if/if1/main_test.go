// if1
// 让我编译通过！
//
// 使用 if 返回两个数中较大的一个。

// I AM NOT DONE
package main_test

import "testing"

func bigger(a int, b int) int {
	// 补全此函数，返回较大的数字
	// 只使用 if 语句
	return 0
}

func TestTwoIsBiggerThanOne(t *testing.T) {
	if bigger(2, 1) != 2 {
		t.Errorf("2 is bigger than 1")
	}
}

func TestTenIsBiggerThanFive(t *testing.T) {
	if bigger(5, 10) != 10 {
		t.Errorf("10 is bigger than 5")
	}
}
