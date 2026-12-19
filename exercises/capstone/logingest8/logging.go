// 从前面的阶段沿用，已经解答完成。请阅读，不要修改。
package logingest

import (
	"io"
	"log/slog"
	"net/http"
	"time"
)

// NewLogger 返回一个将 JSON 记录写入 w 的日志器，丢弃低于 level 的任何
// 内容。
func NewLogger(w io.Writer, level slog.Level) *slog.Logger {
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: level}))
}

// statusRecorder 包装一个 http.ResponseWriter，以记住写入的状态码。
type statusRecorder struct {
	http.ResponseWriter
	status int
}

// WriteHeader 在传递状态码之前先记录它。
func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

// WithLogging 返回一个处理器，它运行 next 并为每个请求记录一条日志。
func WithLogging(next http.Handler, log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		// 200 是处理器仅写入响应体而从未调用 WriteHeader 时发送的状态码，
		// 因此它是这里正确的默认值。
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		log.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration", time.Since(start),
		)
	})
}
