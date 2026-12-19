// interfaces4
// 接口可以嵌入其他接口。类型通过实现每个被嵌入的方法来满足组合后的
// 接口。实现 *Buffer 上的方法。

// I AM NOT DONE
package main_test

import "testing"

type Reader interface{ Read() string }
type Writer interface{ Write(s string) }

// ReadWriter 同时嵌入 Reader 和 Writer。
type ReadWriter interface {
	Reader
	Writer
}

type Buffer struct {
	data string
}

// FIXME：在 *Buffer 上实现 Read 和 Write。

func useRW(rw ReadWriter) string {
	rw.Write("hello")
	rw.Write(" world")
	return rw.Read()
}

func TestReadWriter(t *testing.T) {
	var rw ReadWriter = &Buffer{}
	if got := useRW(rw); got != "hello world" {
		t.Errorf("want %q, got %q", "hello world", got)
	}
}
