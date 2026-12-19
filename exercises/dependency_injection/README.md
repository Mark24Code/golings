# 依赖注入

依赖注入听起来像框架，实际上是一种习惯：函数或类型接收它的协作者，而不是主动
去获取它们。在 Go 中它不需要容器、注解或代码生成 —— 一个参数加一个接口就是
全部机制。

值得关心的原因不是架构纯粹性。而是直接调用 `os.Stdout`、`time.Now()` 或
数据库句柄的代码，若不提供真实实现就无法测试。把这些注入之后，同一份代码就能
运行在 `bytes.Buffer`、固定时钟和内存存储之上。

## 1. 注入协作者，而非具体对象

```go
// 难以测试 —— 目标被写死了
func Greet(name string) {
    fmt.Printf("Hello, %s!\n", name)
}

// 可测试 —— 目标是参数
func Greet(w io.Writer, name string) {
    fmt.Fprintf(w, "Hello, %s!", name)
}
```

这就是 `di1`，也是整个思路最小的例子。生产环境传入 `os.Stdout`；测试传入
`&bytes.Buffer{}` 并对写入内容进行断言；HTTP 处理器传入 `http.ResponseWriter`。
一个函数，三个目标，无需按目标分支。

`io.Writer` 作为典范约束值得研究：一个方法，由标准库定义，由文件、缓冲区、
网络连接、gzip 包装器以及 `httptest` 记录器共同满足。依赖它的成本为零，
却能换来所有这一切。

## 2. 包装难以测试的部分：时钟、随机性、ID

有些依赖是隐形的，因为它们是包级函数：

```go
type Clock interface {
    Now() time.Time
}

func Greeting(c Clock) string {
    if c.Now().Hour() < 12 {
        return "Good morning"
    }
    return "Good evening"
}
```

`di2`。直接调用 `time.Now()` 会让函数的行为取决于测试运行的时间 —— 一个上午
全通过、午饭后失败的测试套件。有了 `Clock` 参数，测试可以注入
`fixedClock{t: …}` 并固定小时数。

同样的处理适用于 `rand`、UUID 生成、`os.Getenv` 以及任何其他非确定性内容。
接口保持极小 —— 一个方法 —— 而生产实现通常只有三行：

```go
type realClock struct{}
func (realClock) Now() time.Time { return time.Now() }
```

（对于*依赖时间的并发*，Go 现在有比注入时钟更好的答案：`testing/synctest`
让真实的 `time` 包运行在假时钟上 —— 见 `synctest` 章节。对于简单的“现在是
几点”逻辑，注入仍然胜出。）

## 3. 类型的构造函数注入

当多个方法使用同一个依赖时，把它保存在结构体中，并在构造时提供：

```go
type Store interface {
    Save(name string)
    Count() int
}

type Greeter struct {
    store Store            // 依赖，以接口形式存在
}

func NewGreeter(s Store) *Greeter { return &Greeter{store: s} }

func (g Greeter) Greet(name string) string {
    g.store.Save(name)
    return "Hi, " + name
}
```

`di3`。装配只在 `main` 或测试中进行一次，每个方法都能免费使用它。

```ascii
main()                        test
  db := postgres.New(...)       store := &memStore{}
  g  := NewGreeter(db)          g := Greeter{store: store}
        │                             │
        └──► Greeter.store ◄──────────┘
             (same code path, different collaborator)
```

```mermaid
flowchart LR
  M["main()"] --> R["postgres.Store"]
  T["test"] --> F["memStore (fake)"]
  R --> G["Greeter.store: Store"]
  F --> G
  G --> C["Greet() — one implementation"]
```

结构体字段是**接口**，而非具体类型。正是这一行使替换成为可能，也是人们常常
忘记的一点。

## 4. 接口应该放在哪里

Go 的约定与大多数语言相反：**在使用该接口的包中定义接口**，而不是在实现它的
包中。

```go
// package greeter —— 声明它需要什么
type Store interface{ Save(name string); Count() int }

// package postgres —— 返回具体的 *DB，不提及任何接口
func New(dsn string) *DB
```

“接受接口，返回结构体。”使用方的接口只列出它实际使用的方法，因此保持小巧，
而实现可以自由地拥有五十个其他方法，且无人依赖它们。

推论：**在有第二个实现之前不要创建接口** —— 测试替身也算一个实现。只有一个
实现且没有伪造实现的单方法接口纯属仪式。

## 5. 函数也是依赖

对于单方法依赖，函数参数通常比接口更轻量：

```go
func Greeting(now func() time.Time) string { … }

Greeting(time.Now)                                   // 生产环境
Greeting(func() time.Time { return fixed })          // 测试
```

无需类型声明，无需实现结构体。`http.HandlerFunc` 和 `sort.Slice` 是标准库做出
同样选择的地方。当依赖有两个或更多方法，或者它的名字记录了一个值得拥有的概念
时，再使用接口。

## 常见陷阱

- **注入具体类型**（`store *postgres.DB`）毫无意义 —— 字段的类型必须是接口。
- **在实现旁边定义接口**会使其不断增长以镜像实现，这就是五方法接口出现的
  方式。
- **主动去获取依赖的构造函数** —— `NewGreeter()` 在内部调用
  `postgres.New()` —— 正是要解决的问题披上了构造函数的外衣。
- **业务逻辑中的 `time.Now()`** 会让测试依赖于一天中的时间。
- **全局状态是注入的反面。** 包级 `var db *sql.DB` 是无人能够替换的依赖。
- **不要注入一切。** `fmt`、`strings` 以及纯辅助函数没有理由需要可替换。

## 练习列表

- **di1** —— 接受一个 `io.Writer`，让测试能在缓冲区中捕获输出。
- **di2** —— 把 `time.Now()` 隐藏到单方法的 `Clock` 背后，并注入固定时钟。
- **di3** —— 在结构体中持有 `Store` 接口并委托给它。

## 来源参考

- [Go 代码评审意见：接口](https://go.dev/wiki/CodeReviewComments#interfaces)
  —— 来自源头的“接受接口，返回结构体”
- [Effective Go：接口](https://go.dev/doc/effective_go#interfaces)
- [pkg.go.dev: io.Writer](https://pkg.go.dev/io#Writer) —— 典范依赖
- [Learn Go with Tests：依赖注入](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/dependency-injection)

**下一章：[mocking](../mocking/) →** —— 测试时你实际传入的内容，以及这些
替身的两种形态。
