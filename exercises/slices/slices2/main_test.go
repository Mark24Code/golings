// slices2
// 使用 [low:high] 边界取一个子切片。
//
// 子切片包含 low 直到但不包含 high，所以长度为 4 的数组的
// 最后两个元素是 [2:4]。

// I AM NOT DONE
package main_test

import (
	"reflect"
	"testing"
)

// FIXME：使用 [low:high] 边界返回最后两个名字。
func lastTwo(names [4]string) []string {
	return names[]
}

func TestLastTwo(t *testing.T) {
	names := [4]string{"John", "Maria", "Carl", "Peter"}
	want := []string{"Carl", "Peter"}
	if got := lastTwo(names); !reflect.DeepEqual(got, want) {
		t.Errorf("want %v, got %v", want, got)
	}
}
