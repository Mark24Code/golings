# 循环

Go 只有一个循环关键字：`for`。它有三种形态，它们合起来涵盖了其他语言中
`while`、`do`/`until` 和 C 风格循环所做的一切。

## 1. 三段式循环

```go
for i := 0; i < 5; i++ {
    fmt.Println(i) // 0 1 2 3 4
}
```

三个部分，用分号分隔：

| 部分 | 何时运行 | 此处 |
|---|---|---|
| 初始化 | 一次，在第一次迭代之前 | `i := 0` |
| 条件 | 每次迭代之前；为假时循环停止 | `i < 5` |
| 后置 | 每次迭代之后 | `i++` |

`i` 只在循环内部存在。条件是应该仔细阅读的部分：
`i < n` 从 0 开始运行 `n` 次，而 `i <= n` 会包含 `n` 本身。
差一的错误是最常见的循环 bug。

## 2. 仅有条件的循环（Go 的 `while`）

```go
for n > 1 {
    n /= 2
}
```

省去初始化和后置，你就得到了一个 `while` 循环。循环体内必须最终有东西
让条件变为假，否则循环永不结束。

连条件也省去，你会得到一个永远运行的循环，直到其中的
`break` 或 `return`：

```go
for {
    line, err := readLine()
    if err != nil {
        break
    }
    handle(line)
}
```

## 3. `break` 与 `continue`

```go
for i := 0; i < len(nums); i++ {
    if nums[i] == 0 {
        continue // 跳过本次迭代剩余部分，进入下一次
    }
    if nums[i] < 0 {
        break // 完全离开循环
    }
    total += nums[i]
}
```

两者都作用于最内层循环。要从内层循环中离开外层循环，
给外层循环加标签（`outer: for ...`）并写 `break outer`。

## 常见陷阱

- **差一错误。** 检查循环变量的第一个和最后一个值，而不只是检查循环
  “看起来正确”。
- **无限循环。** 在仅有条件的循环中，确保循环体改变了条件所测试的东西。
- **索引越界。** `for i := 0; i <= len(s); i++` 会在最后一次迭代读取
  `s[len(s)]` 并 panic。请使用 `<`。

## 练习列表

- **loops1**：修正一个提前一个数停止的三段式循环。
- **loops2**：编写一个仅有条件的循环。
- **loops3**：用 `continue` 和 `break` 跳过和停止。

## 来源参考

- [Go 语言之旅：For](https://go.dev/tour/flowcontrol/1) 及后续页面
- [Effective Go：For](https://go.dev/doc/effective_go#for)
- [Go 语言规范：For 语句](https://go.dev/ref/spec#For_statements) ·
  [Break](https://go.dev/ref/spec#Break_statements) ·
  [Continue](https://go.dev/ref/spec#Continue_statements)

**下一章：[maps](../maps/) →**，另一个内置集合。之后，
[range](../range/) 给出了对切片和映射更简短的循环写法。
