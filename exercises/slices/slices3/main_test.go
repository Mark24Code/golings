// slices3
// 用 append 向切片添加元素。
//
// append 返回一个新切片，末尾添加了额外的元素。

// I AM NOT DONE
package main_test

import (
	"reflect"
	"testing"
)

// FIXME：把 "Peter" 追加到 names 并返回结果。
func addPeter(names []string) []string {
	return append()
}

func TestAddPeter(t *testing.T) {
	names := []string{"John", "Maria", "Carl"}
	want := []string{"John", "Maria", "Carl", "Peter"}
	if got := addPeter(names); !reflect.DeepEqual(got, want) {
		t.Errorf("want %v, got %v", want, got)
	}
}
