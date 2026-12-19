// stdlib6 — regexp
// regexp 使用正则表达式匹配和提取文本。

// I AM NOT DONE
package main_test

import "testing"

// isEmail 报告 s 是否看起来像一个基本邮箱：something@something.tld。
func isEmail(s string) bool {
	// FIXME：编译一个邮箱形态的模式并匹配字符串（regexp）。
	return false
}

func TestIsEmail(t *testing.T) {
	if !isEmail("a@b.com") {
		t.Error("a@b.com should match")
	}
	if isEmail("nope") {
		t.Error("nope should not match")
	}
	if isEmail("a@b") {
		t.Error("a@b should not match (no top-level domain)")
	}
}
