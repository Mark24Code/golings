// di1
// 注入 io.Writer，使输出可以在测试中被捕获并断言。

// I AM NOT DONE
package main_test

import (
	"bytes"
	"io"
	"testing"
)

// Greet 将 "Hello, <name>!" 写入 w。真实代码可以传入 os.Stdout；测试
// 传入 *bytes.Buffer 并检查写入的内容。
func Greet(w io.Writer, name string) {
	// FIXME：将问候语写入 w —— 哪个 fmt 函数能把格式化文本写入 io.Writer？
	_ = w
}

func TestGreet(t *testing.T) {
	var buf bytes.Buffer
	Greet(&buf, "Go")
	if got, want := buf.String(), "Hello, Go!"; got != want {
		t.Errorf("want %q, got %q", want, got)
	}
}
