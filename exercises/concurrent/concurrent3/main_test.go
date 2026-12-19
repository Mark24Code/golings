// concurrent3
// 让测试通过！
//
// 通过通道发送值并接收它们。

// I AM NOT DONE
package main_test

import (
	"bytes"
	"fmt"
	"testing"
)

func TestSendAndReceive(t *testing.T) {
	var buf bytes.Buffer

	messages := make(chan string)
	sendAndReceive(&buf, messages)

	got := buf.String()
	want := "Hello World"

	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func sendAndReceive(buf *bytes.Buffer, messages chan string) {
	go func() {
		messages <- "Hello"
		messages <- "World"
		close(messages)
	}()

	greeting := <-messages
	fmt.Fprint(buf, greeting)

	// 这里我们只接收了第一条消息
	// 考虑使用 for-range 循环来遍历所有消息
	_, ok := <-messages
	if !ok {
		fmt.Fprint(buf, "Channel is closed")
	}
}
