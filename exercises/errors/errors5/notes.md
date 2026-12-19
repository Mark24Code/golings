## errors5 — 用 errors.Join 合并失败

```go
var errs []error
if len(p) < 8 {
    errs = append(errs, ErrTooShort)
}
if !strings.ContainsAny(p, "0123456789") {
    errs = append(errs, ErrNoDigit)
}
return errors.Join(errs...)
```

**为什么可行**

- `errors.Join`（Go 1.20）把多个错误打包成一个值，`errors.Is` 会匹配其中
  **任意一个**。因此调用者可以分别询问每条规则，而函数一次性报告全部。

**底层原理**

- 当切片为空或每个元素都是 `nil` 时，`Join` 返回 `nil`——这就是“先收集，
  再合并”的写法无需长度检查、且对合法密码返回干净 `nil` 的原因。结果实现
  了 `Unwrap() []error`（注意是切片），这是 `errors.Is` 和 `errors.As` 知道
  如何遍历的多错误形式。

**常见错误**

- 返回 `errors.Join(errs...)` 后用 `==` 测试它。合并错误是一个新的值；只有
  `errors.Is` 能访问其成员。它的 `Error()` 字符串是各成员消息用换行分隔的
  结果。

**关键细节：** 这是校验的正确形式，每轮往返只报告一个失败体验很差。它也是
清理路径同时报告工作错误和 `Close` 失败的方式：
`defer func(){ err = errors.Join(err, f.Close()) }()`。

**另见：** errors2（`%w` 与 `Is`）· errors3（`As`）· defer2（清理错误）·
[本章](../README.md)

**参考资料**

- pkg.go.dev — errors.Join: https://pkg.go.dev/errors#Join
- Go 1.20 release notes: https://go.dev/doc/go1.20#errors
