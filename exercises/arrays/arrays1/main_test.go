// arrays1
// 数组从零开始索引 — 修正越界访问。
//
// 第一个元素在索引 0，长度为 3 的数组的最后一个元素在索引 2。

// I AM NOT DONE
package main_test

import "testing"

// FIXME：使用正确的索引返回第一个和最后一个颜色。
func first(colors [3]string) string { return colors[] }
func last(colors [3]string) string  { return colors[] }

func TestColors(t *testing.T) {
	colors := [3]string{"red", "green", "blue"}
	if got := first(colors); got != "red" {
		t.Errorf(`first: want "red", got %q`, got)
	}
	if got := last(colors); got != "blue" {
		t.Errorf(`last: want "blue", got %q`, got)
	}
}
