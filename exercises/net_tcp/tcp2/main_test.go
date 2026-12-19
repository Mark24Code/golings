// tcp2
// 把字节流分帧成一条条消息。

// I AM NOT DONE
package main_test

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

// Handle 服务一个连接，读取以换行符结尾的命令，直到客户端关闭自己这一侧，
// 并回复每一条命令。每条命令都会转成大写后回显，一行对应一行，而 "QUIT"
// 会结束这段对话。
//
// TCP 交付的是字节流，而不是消息：一次 Read 可能返回半条命令，也可能返回
// 三条命令，所以换行符是唯一能说明一条命令在哪里结束的东西。
func Handle(conn net.Conn) error {
	defer conn.Close()

	r := bufio.NewReader(conn)
	line, err := r.ReadString('\n')
	if err != nil {
		return nil
	}
	// FIXME：一条命令不够。循环读取直到读取失败（客户端干净关闭不是需要
	// 报告的错误），回复每条命令，并在命令为 "QUIT" 时返回。
	_, err = fmt.Fprintf(conn, "%s\n", strings.ToUpper(strings.TrimSuffix(line, "\n")))
	return err
}

func dialHandled(t *testing.T) net.Conn {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		Handle(conn) //nolint:errcheck
	}()

	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	return conn
}

func TestHandleManyCommandsOnOneConnection(t *testing.T) {
	conn := dialHandled(t)
	r := bufio.NewReader(conn)

	for _, want := range []string{"ONE", "TWO", "THREE"} {
		if _, err := fmt.Fprintf(conn, "%s\n", strings.ToLower(want)); err != nil {
			t.Fatal(err)
		}
		got, err := r.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if got != want+"\n" {
			t.Fatalf("got %q, want %q", got, want+"\n")
		}
	}
}

// 一次 Write 携带三条命令，以及一条命令被拆到两次 Write 中：两者都是合法的
// TCP 行为，也都必须产生三条回复。
func TestHandleReframesWhatArrives(t *testing.T) {
	conn := dialHandled(t)
	r := bufio.NewReader(conn)

	if _, err := fmt.Fprint(conn, "one\ntwo\nthr"); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"ONE\n", "TWO\n"} {
		got, err := r.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	}

	if _, err := fmt.Fprint(conn, "ee\n"); err != nil {
		t.Fatal(err)
	}
	got, err := r.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if got != "THREE\n" {
		t.Errorf("a command split across two writes came back as %q", got)
	}
}

func TestHandleQuit(t *testing.T) {
	conn := dialHandled(t)
	if _, err := fmt.Fprint(conn, "QUIT\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := bufio.NewReader(conn).ReadString('\n'); err == nil {
		t.Error("QUIT should end the conversation, not be echoed")
	}
}
