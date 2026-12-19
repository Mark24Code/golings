## errors1 — 错误是你返回的值

```go
func divide(a, b int) (int, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}
```

**为什么可行**

- Go 没有异常：可能失败的函数把 `error` 作为最后一个返回值。`errors.New`
  构建一个错误；`nil` 表示成功，调用者在下一行检查。

**底层原理**

- `error` 是只有一个方法 `Error() string` 的接口。`errors.New` 返回一个指向
  包裹消息的小结构体的指针，所以两次文本相同的 `errors.New` 调用是
  **不同**的值——比较基于身份，这正是哨兵错误能工作的原因。

**常见错误**

- 在返回非 nil 错误的同时返回一个真实值，并期望调用者使用它。约定正好
  相反：当 `err != nil` 时，其他所有返回值都没有意义。像这里一样返回零值。

**关键细节：** 错误字符串使用小写且不加标点——`"division by zero"`，
而不是 `"Division by zero."`——因为它们会被调用者包装进更长的句子中。
`go vet` 的 `ST1005` 检查会强制执行这一规则。

**另见：** errors2（包装）· errors3（自定义类型）· functions4（`(T, error)`
签名）· [本章](../README.md)

**参考资料**

- Effective Go — Errors: https://go.dev/doc/effective_go#errors
- Go Code Review Comments — error strings: https://go.dev/wiki/CodeReviewComments#error-strings
