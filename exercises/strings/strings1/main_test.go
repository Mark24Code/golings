// strings1
// strings 包包含日常字符串工具。

// I AM NOT DONE
package main_test

import "testing"

// slugify 将 s 转为小写并把每个空格替换为连字符。
func slugify(s string) string {
	// FIXME：将输入转为小写，然后把空格替换为连字符（strings 包）。
	return s
}

func TestSlugify(t *testing.T) {
	if got := slugify("Hello World"); got != "hello-world" {
		t.Errorf("want hello-world, got %q", got)
	}
	if got := slugify("Go Is Fun"); got != "go-is-fun" {
		t.Errorf("want go-is-fun, got %q", got)
	}
}
