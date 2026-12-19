// tcp3
// 运行一个在监听器关闭时能干净停止的 accept 循环。

// I AM NOT DONE
package main_test

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

// Serve 接受连接直到 ln 被关闭，依次回复每个连接。
// 每个连接都会得到一行转成大写后的回显。
//
// 关闭监听器是停止服务器的常规方式，所以随后 Accept 返回的错误不是失败：
// net.ErrClosed 表示"我们正在关停"，Serve 会返回 nil。任何其他 Accept
// 错误都是真正的错误，会被返回。
func Serve(ln net.Listener) error {
	conn, err := ln.Accept()
	if err != nil {
		return err
	}
	line, err := bufio.NewReader(conn).ReadString('\n')
	if err == nil {
		fmt.Fprintf(conn, "%s\n", strings.ToUpper(strings.TrimSuffix(line, "\n"))) //nolint:errcheck
	}
	conn.Close()
	// FIXME：服务连接直到监听器关闭，而不只是处理一个。
	// 把上面的 接受-回复-关闭 包进一个循环，并决定在 ln 关闭后 Accept
	// 返回的错误该如何处理：errors.Is(err, net.ErrClosed) 是关停，不是失败。
	return errors.New("Serve handled one connection and gave up")
}

func ask(t *testing.T, addr, cmd string) string {
	t.Helper()
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err := fmt.Fprintf(conn, "%s\n", cmd); err != nil {
		t.Fatal(err)
	}
	reply, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	return reply
}

func TestServeHandlesManyConnections(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- Serve(ln) }()

	for _, cmd := range []string{"one", "two", "three"} {
		want := strings.ToUpper(cmd) + "\n"
		if got := ask(t, ln.Addr().String(), cmd); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}

	// 关闭监听器必须停止 Serve，而且停止时不能有错误。
	ln.Close()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Serve after close: %v, want nil", err)
		}
	case <-time.After(5 * time.Second):
		t.Error("Serve did not return after the listener was closed")
	}
}
