# 错误

Go 没有异常。可能失败的函数会把 `error` 作为最后一个返回值，调用者则在
紧接着的下一行决定如何处理它。这就是全部模型，它产生的 `if err != nil`
代码块是这门语言最容易辨认的特征。

背后的类型非常小：

```go
type error interface {
    Error() string
}
```

任何带有 `Error() string` 方法的类型都是 error。其余的一切——哨兵错误、
包装、`Is`、`As`、`Join`——都是建立在这一个方法之上的约定和标准库辅助
函数。这六个练习覆盖整套工具。

## 1. 错误是值

```go
func divide(a, b int) (int, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}

q, err := divide(10, 0)
if err != nil {
    return err
}
```

`errors.New` 创建一个值；`fmt.Errorf` 创建一个带格式化的值。两者都返回一个
`error`，你可以比较、存储、记录日志或向上返回。行为准则：

- **成功时返回 `nil`**——接口的零值，表示“没有错误”。
- **错误是最后一个返回值**，当它非 nil 时，其他返回值都没有意义。
- **要么处理要么返回，不要两者都做。** 记录日志*并且*返回错误会把同一个
  失败在调用栈上打印五次。
- **错误字符串使用小写且不加标点**（`"connection refused"`，而不是
  `"Connection refused."`），因为它们会被包装进更大的句子中。

## 2. 包装：`%w` 构建调用链

每一层都想添加上下文，同时不破坏收到的错误：

```go
if err := readFile(name); err != nil {
    return fmt.Errorf("load config %q: %w", name, err)
}
```

`%w` 动词把原始错误存进新错误内部。`%v` 会把它压平成文本并切断链条——
这正是 `errors6` 中的 bug：中间层用了 `%v`，导致 `errors.Is` 无法看穿。

```ascii
fmt.Errorf("startup: %w", …)          errors.Is 沿这条链查找：
   └─ fmt.Errorf("load config: %w", …)
        └─ fmt.Errorf("read file: %w", …)
             └─ ErrNotFound              <- 找到

任意一层换成 %v：
   "startup: load config: read file: not found"   <- 一条扁平字符串，链被切断
```

```mermaid
flowchart LR
  A["startup: %w"] --> B["load config: %w"]
  B --> C["read file: %w"]
  C --> D["ErrNotFound"]
  E["errors.Is(err, ErrNotFound)"] -.遍历.-> D
```

## 3. 匹配：哨兵用 `Is`，类型用 `As`

**哨兵（sentinel）** 是包级别的错误值，供调用者测试：

```go
var ErrNotFound = errors.New("not found")

if errors.Is(err, ErrNotFound) { … }     // errors2, errors6
```

`errors.Is` 会反复解包并逐环用 `==` 比较（或调用错误自身的 `Is` 方法）。
绝不要用 `err == ErrNotFound` 比较——它只在没有任何包装时才有效，而调用者
无法依赖这种保证。

**自定义类型** 携带关于失败的更多数据：

```go
type ValidationError struct{ Field string }

func (e *ValidationError) Error() string {
    return fmt.Sprintf("invalid field %q", e.Field)
}

var ve *ValidationError
if errors.As(err, &ve) {
    log.Println(ve.Field)      // errors3 — 可以恢复出字段
}
```

`errors.As` 遍历同一条链，寻找可赋值给**你传入的指针**的错误，并将其赋值。
注意接收者：`Error()` 声明在 `*ValidationError` 上，因此满足 `error` 的
类型是指针——返回 `&ValidationError{…}`，并匹配到 `*ValidationError`。

如果调用者只需要知道*哪一种*失败，用哨兵；如果需要从中取出细节，用类型。

## 4. `errors.Join`：同时处理多个失败

```go
var errs []error
if len(p) < 8            { errs = append(errs, ErrTooShort) }
if !strings.ContainsAny(p, "0123456789") { errs = append(errs, ErrNoDigit) }
return errors.Join(errs...)      // errors5
```

`errors.Join`（Go 1.20）返回一个包装了所有这些错误的错误——当切片为空或
全为 nil 时返回 `nil`，这让“先收集再合并”的写法无需检查长度即可工作。
`errors.Is` 会匹配合并错误中的**任意一个**，因此校验结果可以一起报告，
而不必每轮往返报告一个。

## 5. `panic` / `recover` 不是错误处理

panic 会沿栈展开，期间运行 deferred 调用，除非有东西 recover，否则会杀死
程序。请把它留给**程序员错误**——不可能的状态、被破坏的不变量——而不是
文件缺失或请求错误。

```go
func safeRun(fn func()) (err error) {
    defer func() {
        if r := recover(); r != nil {
            err = fmt.Errorf("recovered: %v", r)
        }
    }()
    fn()
    return nil
}
```

这就是 `errors4`，这种写法有三个要求：`recover()` 必须**由 deferred 函数
直接调用**（不能嵌套更深），返回值必须是**具名的**以便闭包赋值，并且
panic 的值是 `any`，所以你要格式化它，而不是把它当作 error 处理。

正当用途很有限：库在自身边界处转换 panic（`encoding/json` 在内部这样做）、
服务器的顶层处理器防止一个坏请求拖垮整个进程，以及 `MustCompile` 风格的
辅助函数在初始化时因程序员的错误输入而 panic。其他所有地方都应返回
error。

注意**任意** goroutine 中的 panic 都会拖垮整个进程——`main` 中的 `recover`
救不了 worker goroutine 中的 panic。每个 goroutine 如果需要 recover，就得
自己处理。

## 常见陷阱

- **用 `%v` 代替 `%w` 会悄悄破坏 `errors.Is`**——消息看起来一样，只有测试
  能抓到它。
- **具体错误类型的 nil 指针不是 nil error。** 把 `*ValidationError(nil)`
  作为 `error` 返回，会得到 `err != nil` 但里面什么都没有——应返回字面量
  `nil`。
- **`err == ErrNotFound` 一旦有人包装就会失效。** 用 `errors.Is`。
- **`errors.As` 需要指向目标的指针**：`var ve *ValidationError;
  errors.As(err, &ve)`。
- **不要既记录日志又返回。** 选一个。
- **deferred 函数之外调用 `recover()` 返回 nil**，什么都不做。
- **包装是一个 API 决策**：`%w` 让内部错误成为你契约的一部分，调用者可能
  依赖它。当你刻意不想要这样时，就用 `%v`。

## 练习列表

- **errors1** — 除数为零时返回真正的 error 而不是 `nil`。
- **errors2** — 用 `%w` 包装哨兵错误，让 `errors.Is` 能找到它。
- **errors3** — 实现自定义错误类型并用 `errors.As` 取出来。
- **errors4** — 在 deferred 闭包中 recover 一个 panic，并转换为具名返回值
  错误。
- **errors5** — 用 `errors.Join` 合并多个校验失败。
- **errors6** — 找出三层调用链中切断 `errors.Is` 的那个 `%v`。

## 来源参考

- [Go blog: Working with Errors in Go 1.13](https://go.dev/blog/go1.13-errors) —
  `%w`、`Is`、`As` 以及它们存在的原因
- [Go blog: Errors are values](https://go.dev/blog/errors-are-values)
- [Go blog: Defer, Panic, and Recover](https://go.dev/blog/defer-panic-and-recover)
- [pkg.go.dev: errors](https://pkg.go.dev/errors) — `Is`、`As`、`Join`、`Unwrap`
- [Effective Go: Errors](https://go.dev/doc/effective_go#errors) ·
  [Go Code Review Comments: error strings](https://go.dev/wiki/CodeReviewComments#error-strings)

**下一篇：[testing](../testing/) →**，为这些章节构建的代码编写检查，
包括其错误路径。
