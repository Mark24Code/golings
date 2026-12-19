// files2 — 使用 bufio.Scanner 逐行读取
// bufio.Scanner 一次一行地读取任意 io.Reader，而不必将整个输入载入内存——
// 这是处理文件或 stdin 的常见方式。

// I AM NOT DONE
package main_test

import (
	"bufio"
	"io"
	"strings"
	"testing"
)

// countLines 返回从 r 中读取的行数。
func countLines(r io.Reader) int {
	scanner := bufio.NewScanner(r)
	n := 0
	// FIXME：让 scanner 一次前进一行，并逐行计数。
	return n
}

func TestCountLines(t *testing.T) {
	r := strings.NewReader("alpha\nbeta\ngamma\n")
	if got := countLines(r); got != 3 {
		t.Errorf("want 3, got %d", got)
	}
}
