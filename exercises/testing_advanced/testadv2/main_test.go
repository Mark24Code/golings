// testadv2 — 模糊测试
// 模糊测试（func FuzzXxx(*testing.F)）喂入生成的输入以查找边界情况；
// 它的种子语料库在普通的 `go test` 期间也会运行。
// 这里的 reverse 有缺陷：它反转的是字节（BYTES），会破坏多字节 UTF-8。
// 请将其改为反转 rune（RUNES），使种子 "Hello, 世界" 保持有效。

// I AM NOT DONE
package main_test

import (
	"testing"
	"unicode/utf8"
)

// reverse 应按 rune 反转 s，使其往返一致并保持有效的 UTF-8。
func reverse(s string) string {
	// FIXME：按 rune 而非字节反转，使多字节字符得以保留。
	b := []byte(s)
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}

func FuzzReverse(f *testing.F) {
	for _, seed := range []string{"hello", "", "abc", "Hello, 世界"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		rev := reverse(s)
		if got := reverse(rev); got != s {
			t.Errorf("reverse twice = %q, want original %q", got, s)
		}
		if utf8.ValidString(s) && !utf8.ValidString(rev) {
			t.Errorf("reverse(%q) produced invalid UTF-8", s)
		}
	})
}
