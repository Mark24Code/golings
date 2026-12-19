## testadv1 — 表驱动子测试

```go
func fizzbuzz(n int) string {
    switch {
    case n%15 == 0:
        return "FizzBuzz"
    case n%3 == 0:
        return "Fizz"
    case n%5 == 0:
        return "Buzz"
    default:
        return strconv.Itoa(n)
    }
}
```

**为什么可行**

- 表把每个输入与其期望输出配对，而 `t.Run` 为每个用例提供独立的子测试。
  `%15` 的分支必须放在**最前面**：15 同时能被 3 和 5 整除，如果放到后面就
  永远执行不到。

**底层原理**

- 每个 `t.Run` 都是一个有名字的真实子测试，因此失败时能指出是哪个用例，
  `go test -run 'TestFizzBuzz/multiple_of_five'` 只运行指定的那一个。
  名称中的空格在路径中会变成下划线。

**常见错误**

- 用 `t.Errorf("wrong answer")` 报告失败。好的消息会写明**输入、实际结果和
  期望结果** —— `fizzbuzz(5) = "Fizz", want "Buzz"` —— 这样仅凭消息就足以
  采取行动，无需打开文件。

**关键细节：**这是 Go 测试的*那个*惯用模式：添加一个用例只需一行，而且这种
结构能克制“每个函数只测一件事”的冲动。在子测试中使用 `t.Parallel()` 可并发
运行各用例，并且从 Go 1.22 起不再需要旧的 `tc := tc` 拷贝。

**另见：**testadv2（模糊测试）· testadv3（`httptest`）· switch2 ·
mock1 · [本章](../README.md)

**参考资料**

- Go 博客 — 使用子测试和子基准测试：https://go.dev/blog/subtests
- Go Wiki — TableDrivenTests：https://go.dev/wiki/TableDrivenTests
