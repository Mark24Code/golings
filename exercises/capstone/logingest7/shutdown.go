// 从前面的阶段沿用，已经解答完成。请阅读，不要修改。
package logingest

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

// Serve 在 ln 上为 h 提供服务，直到 ctx 被取消，然后优雅停机，给正在处理
// 中的请求最多 grace 的时间来完成。
func Serve(ctx context.Context, ln net.Listener, h http.Handler, grace time.Duration) error {
	srv := &http.Server{
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// 缓冲大小为 1，这样即使下面的 select 已经继续前进，这个 goroutine
	// 也能始终发送并退出。
	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(ln) }()

	select {
	case err := <-serveErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		// 派生自 Background 而不是 ctx：ctx 已经被取消，一出生就过期的
		// context 会让 Shutdown 立即杀死正在处理中的请求。
		shutCtx, cancel := context.WithTimeout(context.Background(), grace)
		defer cancel()
		return srv.Shutdown(shutCtx)
	}
}
