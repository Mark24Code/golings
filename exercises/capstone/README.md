# Capstone — 一个并发日志摄取服务

本课程中的其他每个主题都只孤立地演练一个概念。capstone 恰恰相反：它围绕同一个程序展开，分为八个阶段，每个阶段都会增加一层真实服务确实需要的功能，并继承此前做出的每一个决定。

该服务通过 HTTP 接收日志事件，对其进行校验，通过工作池分批处理，在并发访问下安全地存储，以结构化方式记录日志，在不丢失工作的情况下优雅停机，解析不受信任的文本格式，并暴露性能分析端点。

这些也是本仓库中仅有的**包模式（package-mode）**练习：每个阶段横跨一个目录中的多个文件，golings 会编译整个目录，而前面的阶段在进入时已经是解答好的状态——因此你可以从任意阶段开始，也可以重置某一个阶段而不影响其余阶段。

## 1. 架构，以及它如何演进

```mermaid
flowchart LR
  C["客户端"] -->|"POST /events"| M["ServeMux<br/>+ 日志中间件"]
  M --> H["处理器<br/>解码 + 校验"]
  H -->|"Submit"| P["工作池<br/>N 个 goroutine"]
  P --> S["Store<br/>RWMutex + map"]
  M -->|"GET /events/{source}"| S
  D["/debug/pprof/"] -.-> M
  X["SIGINT"] -.->|"context"| M
```

```ascii
                  ┌── 中间件：slog + 状态码捕获
  POST /events ──►│  处理器 ──► jobs chan ──► worker 1 ─┐
                  │  （解码、                 worker 2 ─┼──► Store
  GET /events/… ──┤   校验）                 worker 3 ─┘    （RWMutex）
                  └── /debug/pprof/                            ▲
                                                               │
  SIGINT ──► ctx 取消 ──► Shutdown ──► 排空工作池 ──► 退出 ─────┘
```

每个阶段都是这幅图的一层：

| 阶段 | 新增内容 | 涉及的章节 |
|---|---|---|
| **logingest1** | `Event` 模型：结构体标签、校验、哨兵错误、`%w` | structs · errors · stdlib_essentials |
| **logingest2** | 并发安全的 `Store`：`RWMutex`、防御性拷贝 | goroutine_safety · maps · slices |
| **logingest3** | HTTP 接口层：`ServeMux` 模式、JSON 输入/输出、状态码 | http_server · errors |
| **logingest4** | 处理器与存储之间的工作池 | concurrency_patterns · channels |
| **logingest5** | 取消与优雅停机 | context · http_server_advanced |
| **logingest6** | `log/slog` 与请求日志中间件 | structured_logging · http_server |
| **logingest7** | 解析不受信任的文本，并用模糊测试验证 | strings · testing_advanced |
| **logingest8** | 在服务自己的 mux 上使用 `net/http/pprof` | profiling |

## 2. 值得注意的设计决策

**阶段 1 — 模型负责自己的校验。** `Event.Validate()` 返回用 `%w` 包装的 `ErrInvalidEvent`，因此处理器可以用 `errors.Is` 返回 400，而不必匹配错误字符串。把校验放在类型上，正是后面每一层都不必重复检查的原因。

**阶段 2 — 存储返回副本。** 如果一个方法把内部切片交出去，就等于把锁所保护的东西交了出去；读取方随后会与持有互斥锁的写入方竞争，照样会看到撕裂的数据。使用 `RWMutex` 是因为读操作占主导，返回时用 `slices.Clone` 复制。

**阶段 3 — 路由就是 mux。** `"POST /events"` 和 `"GET /events/{source}"` 取代了过去需要的 `switch r.Method` 加 `strings.Split(r.URL.Path, "/")`，而 `r.PathValue("source")` 用于读取路径段。

**阶段 4 — 工作池是背压，而不是速度。** 每个请求一个 goroutine 会把突发的连接变成一大群 goroutine 一起冲击同一把锁。让固定数量的 N 个 worker 排空同一个通道可以限制并发，而 `Submit` 可以同时从每个处理器 goroutine 安全调用。

**阶段 5 — 停机有明确的形状。** 取消 context，用 `srv.Shutdown` 停止接受新连接，*然后*关闭 jobs 通道并等待 worker 结束。如果反过来，worker 就可能向已关闭的通道发送，或者正在处理中的请求会丢失它的事件。`http.ErrServerClosed` 是成功路径，而不是错误。

**阶段 6 — 中间件能看到处理器写了什么。** 要记录状态码，你需要把 `http.ResponseWriter` 包装进一个记录器类型，因为真正的 ResponseWriter 不会告诉你状态码。属性以键值对形式传入，因此输出是可查询的。

**阶段 7 — 不受信任的输入正是 panic 的藏身之处。** 以竖线分隔、只有三个字段而不是四个字段的一行是错误请求，而不是崩溃——解析器在索引之前检查字段数量，模糊测试目标会用生成的输入证明这一点。

**阶段 8 — 性能分析应当是有意为之。** `net/http/pprof` 注册在 `http.DefaultServeMux` 上；这个服务有自己的 mux，因此这些端点之所以出现，只是因为有代码显式转发了该前缀。这正是应有的做法——一次意外的空白导入不应该把调试端点公开出去。

## 3. 如何完成本主题

```sh
mise run watch                      # 按课程顺序运行的 TUI
./bin/golings run logingest4        # 或者直接运行某一个阶段
./bin/golings reset logingest4      # 恢复某一个阶段而不影响其他阶段
```

每个阶段的目录都包含前面阶段的文件，并标记为*“从前面的阶段沿用，已经解答完成。请阅读，不要修改。”*阅读它们——重点在于看到你正在添加的这一层如何与前文已有的层契合——并且只修改 `FIXME` 指出的部分。

每个阶段的测试都以 `-race` 运行，而且一个阶段只有通过 `golangci-lint` 检查才算完成，因此并发必须真正正确，而不只是一次性碰巧通过。

## 常见陷阱

- **不要修改从前沿用过来的文件。** 当前阶段的测试依赖它们。
- **停机顺序很重要**：停止接收、排空、然后关闭。
- **绝不要交出锁所保护的切片**——克隆它。
- **`errors.Is` 需要一路使用 `%w`**；一个 `%v` 就会让 400 变成 500。
- **先设置响应头再写入**，并在 `http.Error` 之后 `return`。
- **jobs 通道无缓冲的工作池会施加背压**——这是特性，而不是需要靠缓冲消除的缺陷。
- **`-race` 在这里不是可选项。** 八个阶段中有四个涉及并发。

## 练习列表

- **logingest1** — `Event` 模型、标签，以及被包装的哨兵错误。
- **logingest2** — 由 `RWMutex` 保护的存储，返回副本。
- **logingest3** — 方法 + 通配符路由，以及 JSON 编码/解码。
- **logingest4** — 处理器背后的固定大小工作池。
- **logingest5** — context 取消与优雅停机。
- **logingest6** — `slog` 与请求日志中间件。
- **logingest7** — 针对不受信任输入加固的文本解析器，并经过模糊测试。
- **logingest8** — 在服务自己的 mux 上使用 `net/http/pprof`。

## 来源参考

- [pkg.go.dev: net/http](https://pkg.go.dev/net/http) ·
  [log/slog](https://pkg.go.dev/log/slog) ·
  [sync.RWMutex](https://pkg.go.dev/sync#RWMutex) ·
  [net/http/pprof](https://pkg.go.dev/net/http/pprof)
- [Go blog: Pipelines and cancellation](https://go.dev/blog/pipelines) ·
  [Working with Errors](https://go.dev/blog/go1.13-errors) ·
  [Routing enhancements](https://go.dev/blog/routing-enhancements)
- [pkg.go.dev: Server.Shutdown](https://pkg.go.dev/net/http#Server.Shutdown)
- [Go: Fuzzing tutorial](https://go.dev/doc/tutorial/fuzz)

**语言课程到此结束。** 你最终完成的服务很小，但其中没有任何东西是玩具：同样的形态——在边缘做校验、限制并发、结构化记录日志、干净地停机、有意识地做性能分析——正是生产级 Go 服务的组成方式。

**下一步：[net_tcp](../net_tcp/) →** —— 入门路径：三章标准库内容，语言路线图没有理由覆盖它们，而系统项目离开它们就无法开始。
