// logingest5
// 第五阶段是停机。一收到信号就立刻终止的服务会丢弃它正在回答的请求；
// 永不终止的服务则不得不被强制杀死。优雅停机是中间路线：停止接受新工作，
// 让正在处理的工作完成，然后在一个截止时间后放弃等待。

// I AM NOT DONE
package logingest

import (
	"context"
	"net"
	"net/http"
	"time"
)

// Serve 在 ln 上为 h 提供服务，直到 ctx 被取消，然后优雅停机，给正在处理
// 中的请求最多 grace 的时间来完成。
//
// 干净停机时返回 nil。http.ErrServerClosed 是 Serve 在 Shutdown 之后报告的
// 错误，它意味着一开始按计划进行，因此不会传递给调用方。接受连接失败才是
// 真正的错误，会被返回。
func Serve(ctx context.Context, ln net.Listener, h http.Handler, grace time.Duration) error {
	srv := &http.Server{
		Handler: h,
		// 如果没有读取超时，打开连接却从不发送任何内容的客户端会无限期
		// 占据一个槽位。
		ReadHeaderTimeout: 5 * time.Second,
	}

	// FIXME：缺少三样东西。
	//
	//  1. srv.Serve(ln) 必须在自己的 goroutine 中运行，无论返回什么都报告到
	//     一个带缓冲的通道上。缓冲大小为 1，这样即使已经没有人监听，该
	//     goroutine 也能始终发送并退出——否则它会泄漏。
	//
	//  2. 在该通道和 ctx.Done() 上 select。通道上的值表示服务器自行停止；
	//     把 http.ErrServerClosed 视作成功（errors.Is），其他任何值作为要
	//     返回的错误。
	//
	//  3. 当 ctx 被取消时，为停机构建一个*独立的*截止时间 context，并用它
	//     调用 srv.Shutdown：
	//
	//		shutCtx, cancel := context.WithTimeout(context.Background(), grace)
	//		defer cancel()
	//		return srv.Shutdown(shutCtx)
	//
	//     它必须派生自 Background，而不是 ctx。此时 ctx 已经被取消，因此
	//     从它派生的 context 一出生就已过期，Shutdown 会立即杀死正在处理
	//     中的请求——而这正是你想要避免的事情。
	//
	// 你需要导入 "errors"。
	//
	// 目前它在提供任何服务之前就返回了，因此每个请求都会失败。
	_ = srv
	return nil
}
