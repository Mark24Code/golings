// reflect1
// 使用 reflect 包在运行时检视一个值的 kind。

// I AM NOT DONE
package main_test

import "testing"

// describe 以字符串形式返回 x 的 kind——例如 42 -> "int"，
// "hi" -> "string"，[]int{} -> "slice"。
func describe(x any) string {
	// FIXME：导入 "reflect" 并返回 reflect.TypeOf(x).Kind().String()。
	return ""
}

func TestDescribe(t *testing.T) {
	cases := []struct {
		in   any
		want string
	}{
		{42, "int"},
		{"hi", "string"},
		{3.14, "float64"},
		{[]int{1}, "slice"},
		{map[string]int{}, "map"},
	}
	for _, c := range cases {
		if got := describe(c.in); got != c.want {
			t.Errorf("describe(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}
