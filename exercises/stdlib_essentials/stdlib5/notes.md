## stdlib5 — strconv

```go
func parseAndDouble(s string) (int, error) {
    n, err := strconv.Atoi(s)
    if err != nil {
        return 0, err
    }
    return n * 2, nil
}
```

**为什么可行**

- `strconv.Atoi` 把字符串解析为 `int` 并返回 `(int, error)`。检查错误才能
  区分“用户输入了乱码”和“用户输入了 0”——否则两者看起来都像是零值。

**底层原理**

- 失败时返回的是 `*strconv.NumError`，其中携带函数名、输入内容以及底层原因
  （`ErrSyntax` 或 `ErrRange`），所以 `errors.Is(err, strconv.ErrRange)` 可以
  区分“不是数字”和“对 int 来说太大”。

**常见错误**

- 用 `string(65)` 渲染数字。那是 **rune 转换**，产生 `"A"`；
  `strconv.Itoa(65)` 得到 `"65"`。`go vet` 会对前者报警。

**关键细节：** `strconv.Itoa`/`Atoi` 比 `fmt.Sprintf("%d", n)` / `fmt.Sscanf`
快好几倍，而且准确表达其意图。该包还提供 `ParseFloat`、`ParseBool`、
`ParseInt`（带进制和位宽）以及 `Quote`。

**另见：** errors1（返回错误）· primitive_types5（数值类型）·
cli1（解析用户输入）· [本章](../README.md)

**参考资料**

- pkg.go.dev — strconv: https://pkg.go.dev/strconv
- pkg.go.dev — strconv.NumError: https://pkg.go.dev/strconv#NumError
