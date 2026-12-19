package logingest

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"testing"
	"time"
)

// listen 返回一个监听空闲回环端口的监听器，以及对应的基础 URL。
// 端口 0 让内核自行选择，因此并行运行的测试永远不会冲突。
func listen(t *testing.T) (net.Listener, string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	return ln, "http://" + ln.Addr().String()
}

// start 在后台运行 Serve，并返回一个携带其返回值的通道，这样测试就可以
// 同时断言时序和错误。
func start(ctx context.Context, ln net.Listener, h http.Handler, grace time.Duration) <-chan error {
	errc := make(chan error, 1)
	go func() { errc <- Serve(ctx, ln, h, grace) }()
	return errc
}

// 本文件中的每个请求都通过带超时的客户端发出。监听器在 Serve 运行之前就
// 已经打开，因此一个从不接受连接的 Serve 仍然会完成 TCP 握手——直接使用
// http.Get 会永远阻塞而不是失败，测试就会挂起而不是报告错误。
func client(timeout time.Duration) *http.Client {
	return &http.Client{Timeout: timeout}
}

// waitReady 轮询直到服务器响应，这样启动缓慢就不会被当成偶发失败。
func waitReady(t *testing.T, url string) {
	t.Helper()
	c := client(200 * time.Millisecond)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := c.Get(url)
		if err == nil {
			resp.Body.Close()
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("server never became ready: Serve is not serving on the listener")
}

func TestServeAnswersRequestsWhileContextIsLive(t *testing.T) {
	ln, url := listen(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	h := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "ok")
	})
	errc := start(ctx, ln, h, time.Second)
	waitReady(t, url)

	resp, err := client(2 * time.Second).Get(url)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if string(body) != "ok" {
		t.Errorf("body = %q, want %q", body, "ok")
	}

	cancel()
	if err := <-errc; err != nil {
		t.Errorf("Serve returned %v, want nil", err)
	}
}

// 取消 context 必须真正停止服务器，而且要足够快。
func TestServeReturnsAfterCancel(t *testing.T) {
	ln, url := listen(t)
	ctx, cancel := context.WithCancel(context.Background())

	h := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {})
	errc := start(ctx, ln, h, time.Second)
	waitReady(t, url)

	cancel()
	select {
	case err := <-errc:
		if err != nil {
			t.Errorf("Serve returned %v, want nil for a clean shutdown", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Serve ignored the cancelled context and kept running")
	}
}

// 优雅停机的意义所在：当信号到达时已经在处理的请求仍然会得到它的响应。
func TestServeLetsInFlightRequestFinish(t *testing.T) {
	ln, url := listen(t)
	ctx, cancel := context.WithCancel(context.Background())

	// 就绪探测和慢请求需要不同的路由：探测慢处理器会过早触发 `started`
	// 信号，并且让探测超时。
	started := make(chan struct{})
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, _ *http.Request) {})
	mux.HandleFunc("GET /slow", func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		// 足够长，让下面的 cancel 落在请求处理中途；又远短于宽限期，因此
		// 正确的实现总能完成。
		time.Sleep(300 * time.Millisecond)
		fmt.Fprint(w, "finished")
	})
	errc := start(ctx, ln, mux, 5*time.Second)
	waitReady(t, url+"/ready")

	type result struct {
		body string
		err  error
	}
	resc := make(chan result, 1)
	go func() {
		resp, err := client(10 * time.Second).Get(url + "/slow")
		if err != nil {
			resc <- result{err: err}
			return
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(resp.Body)
		resc <- result{body: string(b), err: err}
	}()

	<-started
	cancel() // 处理器仍在运行时开始停机

	select {
	case res := <-resc:
		if res.err != nil {
			t.Fatalf("in-flight request failed during shutdown: %v", res.err)
		}
		if res.body != "finished" {
			t.Errorf("body = %q, want %q", res.body, "finished")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("in-flight request never completed")
	}

	if err := <-errc; err != nil {
		t.Errorf("Serve returned %v, want nil", err)
	}
}

// 一旦 Serve 返回，端口就被释放。
func TestServeStopsAcceptingAfterShutdown(t *testing.T) {
	ln, url := listen(t)
	ctx, cancel := context.WithCancel(context.Background())

	h := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {})
	errc := start(ctx, ln, h, time.Second)
	waitReady(t, url)

	cancel()
	if err := <-errc; err != nil {
		t.Fatalf("Serve returned %v, want nil", err)
	}

	if resp, err := client(time.Second).Get(url); err == nil {
		resp.Body.Close()
		t.Error("server still accepted a request after Serve returned")
	}
}
