// tcp1
// 接受一个 TCP 连接并回复它。

// I AM NOT DONE
package main_test

import (
	"bufio"
	"fmt"
	"net"
	"testing"
	"time"
)

// ServeOnce 在 ln 上接受一个连接，从中读取一行以换行符结尾的内容，
// 如果该行是 "PING" 就写回 "PONG\n"，然后关闭连接。完成这一次交换后
// 它就会返回。
func ServeOnce(ln net.Listener) error {
	conn, err := ln.Accept()
	if err != nil {
		return err
	}
	defer conn.Close()

	// FIXME：从 conn 读取一行以换行符结尾的内容，当该行是 "PING" 时
	// 写回 "PONG\n"。在 conn 上包装一个 bufio.Reader 就能使用
	// ReadString('\n')；其他任何情况都是值得返回的错误。
	_ = bufio.NewReader(conn)
	return fmt.Errorf("ServeOnce read nothing")
}

func TestServeOnce(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	done := make(chan error, 1)
	go func() { done <- ServeOnce(ln) }()

	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}

	if _, err := fmt.Fprint(conn, "PING\n"); err != nil {
		t.Fatal(err)
	}
	got, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		t.Fatalf("reading the reply: %v", err)
	}
	if got != "PONG\n" {
		t.Errorf("got %q, want %q", got, "PONG\n")
	}
	if err := <-done; err != nil {
		t.Errorf("ServeOnce: %v", err)
	}
}

func TestServeOnceClosesTheConnection(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	go ServeOnce(ln) //nolint:errcheck

	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	fmt.Fprint(conn, "PING\n") //nolint:errcheck

	// 服务器关闭自己这一侧才会结束这次读取。一个返回却不关闭连接的
	// 处理函数会让客户端一直等到截止时间。
	r := bufio.NewReader(conn)
	if _, err := r.ReadString('\n'); err != nil {
		t.Fatal(err)
	}
	if _, err := r.ReadString('\n'); err == nil {
		t.Error("the server never closed the connection")
	}
}
