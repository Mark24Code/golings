// stdlib2 — io.Reader / io.Writer
// 这两个接口是 Go I/O 的支柱。io.Copy 把字节从任意 Reader 流式复制到任意
// Writer。把 reader 中的数据排入缓冲区。

// I AM NOT DONE
package main_test

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

// readAll 把 r 中的所有内容复制到缓冲区，并作为字符串返回。
func readAll(r io.Reader) (string, error) {
	var buf bytes.Buffer
	// FIXME：用一次调用（io.Copy）把 reader 流式写入缓冲区。
	return buf.String(), nil
}

func TestReadAll(t *testing.T) {
	got, err := readAll(strings.NewReader("hello world"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "hello world" {
		t.Errorf("want %q, got %q", "hello world", got)
	}
}
