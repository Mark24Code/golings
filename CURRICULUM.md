# Golings 课程 — 从入门到进阶

练习按循序渐进的路线排序；`mise run list` 会显示当前实时的练习集合。
用 `mise run watch`（或 `./bin/golings watch`）按顺序完成它们。每个主题文件夹都有
一个包含链接的 `README.md`；每道练习都可以通过 `./bin/golings hint <name>` 获取提示。

工具链：**Go 1.26**（由 mise 固定）。涵盖到 Go 1.26 为止的语言特性
（泛型、`any`、`min`/`max`/`clear`、range-over-int、range-over-func 迭代器）。

---

## 🟢 入门

### 1. 基础
| 主题 | 练习 | 概念 |
|---|---|---|
| variables | 6 | 声明、`:=`、零值、常量 |
| primitive_types | 5 | 数值类型、`byte`、类型转换 |
| if | 2 | 条件语句 |
| switch | 3 | `switch`、无条件的 switch |
| functions | 4 | 参数、多返回值 |
| more_functions | 2 | 递归、可变参数 + 切片展开 |
| strings | 2 | `strings` 包、字节与符文（UTF-8） |

### 2. 集合与循环
| 主题 | 练习 | 概念 |
|---|---|---|
| arrays | 2 | 定长数组、索引 |
| slices | 4 | `make`、切片操作、`append` |
| loops | 3 | 三段式 `for`、仅条件 `for`（Go 的 while）、`break` / `continue` |
| maps | 3 | 键/值、comma-ok |
| range | 3 | 遍历切片与映射 |

---

## 🟡 中级

### 3. 类型与方法
| 主题 | 练习 | 概念 |
|---|---|---|
| structs | 3 | 字段、嵌入、方法 |
| pointers | 3 | `&`/`*`、修改值、值语义与指针语义 |
| methods | 2 | 值接收者与指针接收者、命名类型 |
| interfaces | 4 | 隐式满足、Stringer、类型 switch、接口嵌入 |
| enums | 2 | `iota`、`String()` |

### 4. 函数与错误
| 主题 | 练习 | 概念 |
|---|---|---|
| anonymous_functions | 3 | 闭包 |
| defer | 2 | 后进先出（LIFO）、保证执行的清理 |
| errors | 6 | 错误值、`%w`、`Is`/`As`、自定义类型、`panic`/`recover`、`Join` |
| testing | 3 | `TestXxx(*testing.T)`、`Errorf` 与 `Fatalf`、got/want 消息、测试错误路径 |

### 5. 泛型与现代 Go
| 主题 | 练习 | 概念 |
|---|---|---|
| generics | 4 | 类型参数、约束、泛型 `Stack`、`Reduce` |
| modern | 5 | `min`/`max`/`clear`（1.21）、range-over-int（1.22）、range-over-func 迭代器（1.23）、循环变量作用域（1.22） |
| type_aliases | 3 | 别名与定义类型、泛型类型别名（1.24） |
| iterators | 4 | `iter.Seq`、`iter.Seq2`、`iter.Pull` |
| maps_package | 2 | `maps.Keys`/`Values`、`maps.Collect` |

### 6. 包与模块
| 主题 | 练习 | 概念 |
|---|---|---|
| modules | 11 | `go.mod`、导入路径、导出名称、`internal/`、`require`/`replace`、`/v2` 主版本、`go` 指令、空白导入 + `init`、`go.work`、`go mod tidy`、`go mod vendor` |

### 7. 可测试的设计
| 主题 | 练习 | 概念 |
|---|---|---|
| dependency_injection | 3 | 注入 `io.Writer`、接口依赖注入、构造函数注入 |
| mocking | 2 | spy、stub/fake（测试替身） |

---

## 🔴 进阶

### 8. 并发
| 主题 | 练习 | 概念 |
|---|---|---|
| concurrent | 3 | goroutine、`WaitGroup`、关闭通道 |
| channels | 2 | 缓冲通道、有向通道 |
| select | 3 | 多路复用、超时、非阻塞 |
| sync | 3 | `Mutex`、`Once`、`atomic` |
| context | 3 | 取消、截止时间、值 |
| concurrency_patterns | 3 | 工作池、扇入（fan-in）、流水线 |
| goroutine_safety | 3 | 无泄漏的 goroutine、`errgroup`、取消纪律 |
| synctest | 2 | `testing/synctest` 假时钟（1.25） |

### 9. 标准库与 I/O
| 主题 | 练习 | 概念 |
|---|---|---|
| stdlib_essentials | 7 | JSON、`io`、`slices`、`time`、`strconv`、`regexp`、`omitzero`（1.24） |
| reflection | 2 | `reflect.TypeOf`/`ValueOf`、`Kind`、遍历结构体字段 |
| files | 2 | `os.ReadFile`/`WriteFile`、`bufio.Scanner` |
| http_client | 1 | `http.Get`、读取响应 |
| structured_logging | 3 | `log/slog`、handler、属性 |
| unsafe_pkg | 2 | `unsafe.Pointer`、`unsafe.Slice`——以及何时不该使用 |

### 10. 构建应用
| 主题 | 练习 | 概念 |
|---|---|---|
| http_server | 4 | `HandlerFunc`、`ServeMux` 路由（1.22）、JSON、中间件 |
| http_server_advanced | 3 | 方法模式、路径通配符、优雅关闭 |
| cli | 2 | `flag` 解析、`FlagSet`、位置参数 |
| profiling | 3 | `runtime/pprof`、`ReadMemStats`、自定义 mux 上的 `net/http/pprof` |

### 11. 测试与应用
| 主题 | 练习 | 概念 |
|---|---|---|
| testing_advanced | 4 | 子测试、模糊测试、httptest、基准测试（`b.Loop`） |
| applied | 2 | `sort.Interface`、并发安全的存储（集成） |

### 12. 综合项目
一个跨八个阶段逐步构建的程序——一个并发的 HTTP 日志摄取服务。
这些是仅有的**包模式**练习：每道练习都跨越一个目录下的多个文件，并且每道练习都
已附带之前阶段的解答。

| 主题 | 练习 | 概念 |
|---|---|---|
| capstone | 8 | 哨兵错误、`RWMutex`、方法模式、工作池、优雅关闭、`slog` 中间件、模糊测试、`net/http/pprof` |

---

---

## 🟤 入门坡道（On-ramp）

### 13. 系统知识与 byox 入门坡道
在语言路线图之外的三个章节，以及它们出现在这里的原因：系统项目第一天就需要
的标准库。如果你只想学 Go，可以跳过；如果你接下来要构建的是服务器、解析器或
shell，则是必修的。

| 主题 | 练习 | 概念 |
|---|---|---|
| net_tcp | 4 | `net.Listen`/`Accept`、流式分帧、accept 循环 + `net.ErrClosed`、每连接一个 goroutine |
| binary_encoding | 4 | 大端定长报头、位域、长度前缀帧、`io.ReaderAt` 分页 |
| process_control | 4 | `os/exec` 捕获输出、stdin 管道、退出状态与启动失败的区别、`os/signal` |

---

## 覆盖范围说明

- **A Tour of Go** — 已完全覆盖。
- **Go by Example** — 所有核心语言 + 常见标准库主题均已覆盖。作为语言路线图，
  以下内容被有意省略（不在范围内）：XML、base64、SHA256、text/templates、
  TCP、启动/执行子进程、信号、URL 解析。
- **入门坡道（§13）** — 有意*不*作为语言教学。TCP、二进制格式、`os/exec` 和
  信号不在 Go 路线图的范围内，它们是从完成 golings 到开始一个像
  [byox](https://github.com/madhank93/build-your-own-x) 这样的项目之间的三个缺口。
  终端原始模式（`golang.org/x/term`）暂不包含：它需要额外依赖并且需要真实的终端。
- **Go 版本** — 语言语法更新至 1.26。1.24–1.26 的小众特性（泛型类型别名、
  `testing/synctest`、`new(expr)`、自引用约束）有意不深入练习。
