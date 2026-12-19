// tcp4
// 并发地服务连接，每个连接一个 goroutine。

// I AM NOT DONE
package main_test

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"sync"
	"testing"
	"time"
)

// Counter 被每个连接共享，所以它的方法必须能够安全地被多个 goroutine
// 同时调用。
type Counter struct {
	mu sync.Mutex
	n  int
}

func (c *Counter) Next() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
	return c.n
}

// ServeConcurrent 接受连接直到 ln 被关闭，并在各自的 goroutine 中处理每个
// 连接，这样慢客户端就无法阻塞快客户端。每个连接都会得到来自 c 的序号作为
// 回复。
//
// accept 循环本身保持单线程：一个 goroutine 负责接受连接，而工作被移到别处。
// 这是每个 Go 服务器的形态，包括 http.Server。
func ServeConcurrent(ln net.Listener, c *Counter) error {
	var wg sync.WaitGroup
	defer wg.Wait()

	for {
		conn, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return nil
			}
			return err
		}

		// FIXME：这里一次只处理一个连接，所以慢客户端会阻塞它后面的所有人。
		// 把函数体移入它自己的 goroutine——并让 WaitGroup 保持如实记录，
		// 这样 Serve 就不会在处理函数仍在运行时返回。
		func() {
			defer conn.Close()

			line, err := bufio.NewReader(conn).ReadString('\n')
			if err != nil {
				return
			}
			// 慢客户端应该只占用它自己的 goroutine。
			if line == "SLOW\n" {
				time.Sleep(300 * time.Millisecond)
			}
			fmt.Fprintf(conn, "%d\n", c.Next()) //nolint:errcheck
		}()
	}
}

func request(t *testing.T, addr, cmd string) string {
	t.Helper()
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Error(err)
		return ""
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Error(err)
		return ""
	}
	if _, err := fmt.Fprintf(conn, "%s\n", cmd); err != nil {
		t.Error(err)
		return ""
	}
	reply, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		t.Error(err)
		return ""
	}
	return reply
}

// 同时有六个慢客户端。一次处理一个时它们的等待会累加；并发处理时它们会重叠。
func TestServeConcurrentDoesNotHeadOfLineBlock(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	c := &Counter{}
	go ServeConcurrent(ln, c) //nolint:errcheck

	start := time.Now()
	var wg sync.WaitGroup
	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if reply := request(t, ln.Addr().String(), "SLOW"); reply == "" {
				t.Error("no reply")
			}
		}()
	}
	wg.Wait()

	// 六个客户端，每个 300ms 的工作量。并发服务大约需要 300ms；
	// 一次一个地服务大约需要 1.8s。
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("six connections took %s — are they being served one at a time?", elapsed)
	}
}

// 六个连接必须产生六个不同的数字。用 -race 运行：即使数字碰巧正确，
// 未同步的计数器也会在这里被报告出来。
func TestServeConcurrentCountsEveryConnection(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	c := &Counter{}
	go ServeConcurrent(ln, c) //nolint:errcheck

	var mu sync.Mutex
	seen := map[string]bool{}

	var wg sync.WaitGroup
	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			reply := request(t, ln.Addr().String(), "fast")
			mu.Lock()
			defer mu.Unlock()
			seen[reply] = true
		}()
	}
	wg.Wait()

	if len(seen) != 6 {
		t.Errorf("got %d distinct replies from 6 connections: %v", len(seen), seen)
	}
}
