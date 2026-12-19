// stdlib5 — strconv
// strconv 在字符串和数字（以及其他基础类型）之间进行转换。

// I AM NOT DONE
package main_test

import "testing"

// parseAndDouble 把 s 解析为 int 并返回其两倍值。当 s 不是合法整数时
// 返回错误。
func parseAndDouble(s string) (int, error) {
	// FIXME：把字符串转换为 int（strconv），处理错误，然后将其加倍。
	return 0, nil
}

func TestParseAndDouble(t *testing.T) {
	got, err := parseAndDouble("21")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 42 {
		t.Errorf("want 42, got %d", got)
	}
	if _, err := parseAndDouble("nope"); err == nil {
		t.Error("expected an error for non-numeric input")
	}
}
