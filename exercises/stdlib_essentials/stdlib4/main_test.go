// stdlib4 — time
// Go 使用参考日期（REFERENCE date）而不是 strftime 代码来格式化和解析时间：
//   Mon Jan 2 15:04:05 MST 2006   (即 01/02 03:04:05PM '06 -0700)
// 使用布局 "2006-01-02" 解析日期字符串。

// I AM NOT DONE
package main_test

import (
	"testing"
	"time"
)

// parseDate 把格式为 YYYY-MM-DD 的 s 解析为 time.Time。
func parseDate(s string) (time.Time, error) {
	// FIXME：用 YYYY-MM-DD 日期的参考布局进行解析。
	return time.Time{}, nil
}

func TestParseDate(t *testing.T) {
	d, err := parseDate("2026-06-22")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d.Year() != 2026 || d.Month() != time.June || d.Day() != 22 {
		t.Errorf("got %v, want 2026-06-22", d.Format("2006-01-02"))
	}
}
