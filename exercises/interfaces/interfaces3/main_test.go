// interfaces3
// 使用类型 switch（或逗号 ok 类型断言）恢复接口值所持有的具体类型。

// I AM NOT DONE
package main_test

import (
	"testing"
)

// describe 对整数返回 "int: N"，对字符串返回 "string: S"，
// 其他类型返回 "unknown"。
func describe(v any) string {
	// FIXME：对动态类型（int、string）进行 switch 并分别格式化；默认返回 "unknown"。
	return ""
}

func TestDescribe(t *testing.T) {
	if got := describe(42); got != "int: 42" {
		t.Errorf("int case: got %q", got)
	}
	if got := describe("hi"); got != "string: hi" {
		t.Errorf("string case: got %q", got)
	}
	if got := describe(3.14); got != "unknown" {
		t.Errorf("default case: got %q", got)
	}
}
