// reflect2
// 用反射遍历结构体的字段，为每个字符串字段调用一个函数。

// I AM NOT DONE
package main_test

import "testing"

// walk 访问结构体 x，并用每个字符串字段的值调用 fn。
func walk(x any, fn func(string)) {
	// FIXME：导入 "reflect"。取 v := reflect.ValueOf(x)；对于 0..v.NumField()
	// 中的每个字段 i，如果 v.Field(i).Kind() == reflect.String，则调用
	// fn(v.Field(i).String())。
	_ = x
}

type person struct {
	Name string
	City string
	Age  int
}

func TestWalk(t *testing.T) {
	var got []string
	walk(person{Name: "Go", City: "Internet", Age: 15}, func(s string) {
		got = append(got, s)
	})
	want := []string{"Go", "Internet"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Errorf("want %v, got %v", want, got)
	}
}
