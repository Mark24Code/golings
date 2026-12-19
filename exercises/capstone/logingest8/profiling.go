// logingest8
// 第八阶段是最后一个：暴露运行时 profile，然后组装整个服务。
// net/http/pprof 是为默认 mux 编写的——它的 init() 只把处理器注册到
// http.DefaultServeMux 上，别的什么都不做——因此要把它放到你自己的 mux 上，
// 需要有意识地采取一步操作。

// I AM NOT DONE
package logingest

import (
	"log/slog"
	"net/http"
)

// PprofPrefix 是所有运行时 profile 端点所在的路径前缀。
const PprofPrefix = "/debug/pprof/"

// WithPprof 在 mux 上注册 net/http/pprof 的处理器并返回它。
//
// 这些处理器是显式注册的，而不是通过转发整个 http.DefaultServeMux，因此
// mux 只暴露这些 profile，别的什么都不暴露。
func WithPprof(mux *http.ServeMux) *http.ServeMux {
	// FIXME：在 mux 上注册五个 pprof 处理器：
	//
	//	mux.HandleFunc(PprofPrefix, pprof.Index)
	//	mux.HandleFunc(PprofPrefix+"cmdline", pprof.Cmdline)
	//	mux.HandleFunc(PprofPrefix+"profile", pprof.Profile)
	//	mux.HandleFunc(PprofPrefix+"symbol", pprof.Symbol)
	//	mux.HandleFunc(PprofPrefix+"trace", pprof.Trace)
	//
	// pprof.Index 还提供命名 profile——/debug/pprof/heap、/goroutine、
	// /allocs 以及其他——因此这五次注册就覆盖了全部。
	//
	// 以 `"net/http/pprof"` 的方式导入，而不是空白导入：你在这里调用它的
	// 函数，而不是依赖它的 init()。
	//
	// 目前 mux 原样返回，因此每个 profile 路径都返回 404。
	return mux
}

// NewService 将 capstone 组装成一个 http.Handler：第三阶段的事件路由、
// 上面的运行时 profile，以及围绕两者的请求日志。
func NewService(store *Store, log *slog.Logger) http.Handler {
	// FIXME：构建服务。
	//
	//  1. mux := http.NewServeMux()
	//  2. 将第三阶段的 Server 挂载到根路径：mux.Handle("/", NewServer(store))。
	//     ServeMux 选择最长匹配的模式，因此下面注册的 pprof 路径仍然优先于
	//     这个兜底路由。
	//  3. WithPprof(mux)
	//  4. return WithLogging(mux, log)——把日志器放在最外层，这样 profile
	//     请求也会被记录下来。
	//
	// 目前只接好了事件路由：没有 profile，也没有日志。
	return NewServer(store)
}
