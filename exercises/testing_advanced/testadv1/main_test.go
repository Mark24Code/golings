// testadv1 — 使用 t.Run 的表驱动测试
// 表驱动测试把用例切片与 t.Run 子测试配对，使每个用例独立报告。
// 实现 fizzbuzz 让该表通过。

// I AM NOT DONE
package main_test

import (
	"testing"
)

// fizzbuzz 对 3 的倍数返回 "Fizz"，对 5 的倍数返回 "Buzz"，
// 对 15 的倍数返回 "FizzBuzz"，否则返回该数字的字符串形式。
func fizzbuzz(n int) string {
	// FIXME：应用 FizzBuzz 规则；strconv.Itoa 可将普通数字转为字符串。
	return ""
}

func TestFizzBuzz(t *testing.T) {
	cases := []struct {
		name string
		in   int
		want string
	}{
		{"multiple of three", 3, "Fizz"},
		{"multiple of five", 5, "Buzz"},
		{"multiple of fifteen", 15, "FizzBuzz"},
		{"plain number", 7, "7"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := fizzbuzz(c.in); got != c.want {
				t.Errorf("fizzbuzz(%d) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}
