// switch3
// 让我编译通过！
//
// 使用 switch 根据数字返回星期名称。

// I AM NOT DONE
package main_test

import "testing"

func weekDay(day int) string {
	// 根据整数返回一周中的某一天。
	// 使用 switch 分支来满足下面的所有测试用例
	return "Sunday"
}

func TestWeekDay(t *testing.T) {
	tests := []struct {
		input int
		want  string
	}{
		{input: 0, want: "Sunday"},
		{input: 1, want: "Monday"},
		{input: 2, want: "Tuesday"},
		{input: 3, want: "Wednesday"},
		{input: 4, want: "Thursday"},
		{input: 5, want: "Friday"},
		{input: 6, want: "Saturday"},
	}

	for _, tc := range tests {
		day := weekDay(tc.input)
		if day != tc.want {
			t.Errorf("expected %s but got %s", tc.want, day)
		}
	}
}
