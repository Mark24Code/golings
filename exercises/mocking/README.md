# Mocking（测试替身）

一旦依赖通过接口传入，测试就可以传入别的东西来替代它。在 Go 中，这个“别的东西”
通常就是**测试文件里的十行普通代码**——不需要 mock 库、不需要代码生成、
不需要期望 DSL。

两种形态几乎覆盖了所有情况：**spy** 记录它如何被调用，这样你可以对交互进行断言；
**stub**（或 fake）返回预设结果，这样你可以驱动逻辑，包括那些否则很难到达的
错误路径。

## 1. 简要术语

| 替身 | 作用 | 断言对象 |
|---|---|---|
| **Stub** | 返回预设值 | 你的代码产生的结果 |
| **Spy** | 记录调用，也可以预设返回 | 发生了哪些调用 |
| **Fake** | 真实但简化的实现（内存存储） | 两者皆可 |
| **Mock** | 带预先编程*期望*的替身 | 自动验证 |

Go 的习惯用法偏向前三种。完整的 mock——“期望 `Save` 被调用一次，
以这些参数，按这个顺序”——会把测试耦合到实现的内部细节，而 Go 的工具链没有
任何理由让你偏爱它们。

## 2. Spy：对交互进行断言

有些行为没有返回值；效果*就是*调用本身。告警是典型的例子：

```go
func Alert(n Notifier, temp, threshold int) {
    if temp > threshold {
        n.Notify("too hot")
    }
}

type spyNotifier struct{ messages []string }

func (s *spyNotifier) Notify(msg string) {
    s.messages = append(s.messages, msg)
}
```

`mock1`。测试传入 `&spyNotifier{}`，然后检查两件同等重要的事情：应该告警时
**触发了**，不应该告警时**保持静默**。否定情况正是人们会跳过的，
也正是能捕获比较方向写反的情况。

注意指针接收者——spy 必须把记录写进自身，所以必须以 `&spyNotifier{}` 传递。
值接收者会追加到副本上，测试将什么也看不到。

## 3. Stub：驱动逻辑，包括失败

```go
type Fetcher interface {
    Fetch(id int) (string, error)
}

type fakeFetcher struct{ names map[int]string }

func (f fakeFetcher) Fetch(id int) (string, error) {
    if name, ok := f.names[id]; ok {
        return name, nil
    }
    return "", errors.New("not found")
}
```

`mock2`。预设的映射让一个替身同时服务两个测试：已知 id 走正常路径，
未知 id 走错误分支。要在真实数据库上到达那个错误分支，就意味着故意破坏数据库——
这正是注入值得做的原因。

对于函数形状的依赖，stub 可以是一个保存函数的字段，这样每个测试无需新类型就能设置
自己的行为：

```go
type stubFetcher struct {
    fetch func(id int) (string, error)
}
func (s stubFetcher) Fetch(id int) (string, error) { return s.fetch(id) }
```

## 4. 不实现整个大接口也能伪造

当接口很大而测试只接触一个方法时，**嵌入**它：

```go
type partialStore struct {
    Store              // 嵌入接口 — nil
    saveFunc func(string)
}
func (p partialStore) Save(n string) { p.saveFunc(n) }
```

嵌入的 `Store` 提供方法集的其余部分来满足编译器；调用其中任何一个都会以空指针
解引用 panic，而这正是正确的结果——测试断言了只使用了 `Save`，如果这一点发生变化，
它会大声报错。

## 5. 该断言什么，不该断言什么

测试**你的代码负责的行为**，而不是协作的形状：

```go
// 好 — 结果
if got := WelcomeMessage(f, 1); got != "Welcome, Go!" { … }

// 好 — 效果，当效果本身就是目的时
if len(spy.messages) != 1 { … }

// 脆弱 — 内部实现
if spy.callCount != 3 || spy.lastArgs[0] != "…" { … }
```

固定确切调用顺序的测试会在每一次保持行为不变的重构中失败。这正是 mock 库让写起来
很容易的失败模式，也是手写替身（让过度指定变得难写）往往更经得起时间考验的原因。

另外值得知道的是：对于 HTTP，不要伪造客户端。`net/http/httptest` 给你一个**真实的**
服务器和真实的记录器，它测试的是你实际发送的请求（`testadv3`）。

## 常见陷阱

- **spy 需要指针接收者**，并且必须以 `&spy{}` 传递，否则它的记录会写进副本。
- **也要测试静默路径**——“没有通知”和“通知了”一样是行为。
- **替身应该放在 `_test.go` 文件中。** 随包发布的 fake 是没人要求的 API。
- **除非顺序本身是契约，否则不要断言调用次数和参数顺序。**
- **在测试文件中写 `var _ Notifier = (*spyNotifier)(nil)`** 可以捕获已与接口
  不同步的替身。
- **并发**：被多个 goroutine 调用的 spy 需要互斥锁，否则 `-race` 会替你让测试失败。
- **如果替身很难写，说明接口太大了。** 这是对设计的反馈，而不是对测试的反馈。

## 练习列表

- **mock1**——记录通知的 spy；对触发和静默两种情况都进行断言。
- **mock2**——返回预设数据和错误的 fake fetcher，覆盖两个分支。

## 参考资料

- [pkg.go.dev: testing](https://pkg.go.dev/testing) ·
  [net/http/httptest](https://pkg.go.dev/net/http/httptest)
- [Go Code Review Comments: interfaces](https://go.dev/wiki/CodeReviewComments#interfaces)
- [Learn Go with Tests: Mocking](https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/mocking)
- [Go blog: Testable Examples](https://go.dev/blog/examples)

**中级部分结束。** 接下来：
[stdlib_essentials](../stdlib_essentials/)——课程其余部分所依赖的标准库包。
