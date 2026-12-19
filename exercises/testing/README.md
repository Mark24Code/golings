# 测试

到目前为止大多数练习都附带了一个需要你让它通过的测试。本章把它反过来：
由你来写测试这一端。Go 的测试工具很小巧。`go test` 会找到 `_test.go`
文件，运行其中每个 `TestXxx(t *testing.T)`，并在其调用 `t.Errorf` 或
`t.Fatalf` 时报告测试失败。没有断言辅助函数，所以检查就是一个 `if`
加一条消息。

## 1. `go test` 运行什么

```go
// 文件：math_test.go
package math_test

import "testing"

func TestDouble(t *testing.T) {
    if got := double(4); got != 8 {
        t.Errorf("double(4) = %d, want 8", got)
    }
}
```

三条规则决定一个函数是否是测试：

- 文件名以 `_test.go` 结尾；
- 名字以 `Test` 开头，且下一个字母不是小写（`TestDouble`，而不是 `Testdouble`）；
- 它恰好接收一个 `*testing.T` 并返回空。

签名写错，`go test` 会拒绝构建该包。名字写错（`testDouble`），
它会悄无声息地把它当作一个从不运行的普通函数。

## 2. 失败报告：`Errorf` 与 `Fatalf`

| 调用 | 标记失败 | 继续运行该测试 |
|---|---|---|
| `t.Errorf(...)` | 是 | 是，后续检查仍会报告 |
| `t.Fatalf(...)` | 是 | 否，立即停止该测试 |

默认使用 `Errorf`，这样一次运行就能报告所有错误值。当继续下去毫无意义时
使用 `Fatalf`，通常是因为某个错误意味着你即将检查的那个值已经不可用：

```go
u, err := parseUser("ana:30")
if err != nil {
    t.Fatalf("parseUser error: %v", err) // u 为 nil；检查 u.Name 会 panic
}
if u.Name != "ana" {
    t.Errorf("Name = %q, want %q", u.Name, "ana")
}
```

## 3. 消息：输入、实际值、期望值

失败消息应当让你不用打开文件就能着手修复。约定是
`f(input) = got, want expected`：

```text
abs(-3) = -3, want 3
```

把 `got` 放在 `want` 前面。每个 Go 测试都这样写，读者知道该看哪里。

## 4. 测试失败路径

错误往往才是正确的结果。测试它时要检查的是预期错误是否返回了，
而不是是否没有错误：

```go
_, err := greet("")
if !errors.Is(err, ErrEmptyName) {
    t.Fatalf("greet(\"\") error = %v, want ErrEmptyName", err)
}
```

`errors.Is`（来自 [errors](../errors/) 章节）也会匹配被包装的错误，
因此即使 `greet` 之后用 `%w` 添加了上下文，测试仍能通过。

## 运行测试

```sh
go test ./...                 # 当前目录下的每个包
go test -v ./...              # 同时打印每个测试名及其结果
go test -run TestGreet ./...  # 只运行名称匹配该正则的测试
```

## 常见陷阱

- **从不失败的测试不是测试。** 先故意破坏一次代码，看着测试变红，然后再相信它。
- **goroutine 中的 `t.Fatalf`** 不会停止测试。只在测试自己的
  goroutine 中调用它。
- **从被测代码里取 `want`。** 写 `want := abs(-3)` 会让测试附和代码的任何行为。
  请把期望值字面写出来。

## 练习列表

- **testing1**：修正测试签名，让 `go test` 能运行它。
- **testing2**：把无条件失败变成一个真正的检查。
- **testing3**：用 `errors.Is` 和 `t.Fatalf` 测试错误路径。

## 来源参考

- [pkg.go.dev：testing](https://pkg.go.dev/testing)：`T`、`Errorf`、`Fatalf`、`Run`
- [Go 代码审查意见：有用的测试失败消息](https://go.dev/wiki/CodeReviewComments#useful-test-failures)
- [Go Wiki：TestComments](https://go.dev/wiki/TestComments)：got-before-want 以及其他消息约定
- [`go help test`](https://pkg.go.dev/cmd/go#hdr-Test_packages) 和 [`go help testflag`](https://pkg.go.dev/cmd/go#hdr-Testing_flags)

**函数与错误层级的结尾。** 下一章：[generics](../generics/)，它让一个函数
能跨类型工作，而不放弃这些章节所依赖的检查。表驱动测试、模糊测试和基准测试
稍后会在[高级测试](../testing_advanced/)中出现。
