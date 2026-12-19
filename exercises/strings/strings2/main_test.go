// strings2
// Go 字符串是字节，不是字符。len(s) 数的是字节；一个多字节的
// UTF-8 字符（如 é 或 世）占好几个字节。请改为数 rune。

// I AM NOT DONE
package main_test

import "testing"

// charCount 返回 s 中字符（rune）的数量，而不是字节数。
func charCount(s string) int {
	// FIXME：数 rune，而不是字节 — unicode/utf8 里有个辅助函数。
	return len(s)
}

func TestCharCount(t *testing.T) {
	if got := charCount("hello"); got != 5 {
		t.Errorf("ascii: want 5, got %d", got)
	}
	if got := charCount("héllo"); got != 5 { // é 占 2 个字节
		t.Errorf("accented: want 5, got %d", got)
	}
	if got := charCount("世界"); got != 2 { // 每个 rune 占 3 个字节
		t.Errorf("cjk: want 2, got %d", got)
	}
}
