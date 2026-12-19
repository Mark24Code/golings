// logingest6
// 第六阶段是可观测性。用 fmt.Sprintf 构建的日志行读起来还行，查询起来却
// 很痛苦；log/slog 输出键值对，日志聚合器可以对其进行过滤。请求日志器是
// 中间件，因此它包装任何处理器，而处理器本身并不知道。

// I AM NOT DONE
package logingest

import (
	"io"
	"log/slog"
	"net/http"
)

// NewLogger 返回一个将 JSON 记录写入 w 的日志器，丢弃低于 level 的任何
// 内容。
func NewLogger(w io.Writer, level slog.Level) *slog.Logger {
	// FIXME：构建并返回一个 JSON 日志器：
	//
	//	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level}))
	//
	// 目前它同时忽略了 w 和 level，返回包默认日志器，该日志器把文本写入
	// stderr——因此测试什么也捕获不到。
	return slog.Default()
}

// statusRecorder 包装一个 http.ResponseWriter，以记住写入的状态码。
// ResponseWriter 接口没有提供任何把它读回来的方式，想要记录状态码的中间件
// 必须在响应离开时进行观察。
type statusRecorder struct {
	http.ResponseWriter
	status int
}

// WriteHeader 在传递状态码之前先记录它。
func (r *statusRecorder) WriteHeader(code int) {
	// FIXME：把 code 记录到 r.status 中，然后调用内嵌 ResponseWriter 的
	// WriteHeader，让响应真正发送出去。
	//
	// 忘记后半部分就是经典的中间件 bug：状态码被正确记录，却从未到达
	// 客户端。
	r.ResponseWriter.WriteHeader(code)
}

// WithLogging 返回一个处理器，它运行 next 并为每个请求记录一条包含 method、
// path、status 和 duration 的日志。
func WithLogging(next http.Handler, log *slog.Logger) http.Handler {
	// FIXME：返回一个 http.HandlerFunc，该函数：
	//
	//  1. 记录开始时间，
	//  2. 用 *statusRecorder 包装 w，其 status 初始为 http.StatusOK——
	//     一个写入响应体却从未调用 WriteHeader 的处理器仍然会发送 200，
	//     因此 200 是正确的默认值，而 0 不是有效的状态码，
	//  3. 用记录器调用 next.ServeHTTP，
	//  4. 以 Info 级别记录日志，属性为 "method"、"path"、"status" 和
	//     "duration"，消息为 "request"。
	//
	// 你需要导入 "time"。
	//
	// 目前 next 未经包装直接返回，因此什么也不会被记录。
	return next
}
