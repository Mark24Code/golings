## stdlib6 — regexp，只编译一次

```go
var emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func isEmail(s string) bool { return emailRe.MatchString(s) }
```

**为什么可行**

- 编译把模式变成匹配器；`MatchString` 随后运行它。锚点 `^` 和 `$` 让
  `"a@b"` 匹配失败——没有它们，模式会在字符串内部任意位置匹配。

**底层原理**

- Go 的 `regexp` 实现了 **RE2**：匹配时间与输入长度呈线性关系，从不回溯，
  所以恶意的模式或输入无法造成在其他语言中驱动 ReDoS 攻击的指数级爆炸。
  代价是不支持反向引用和前瞻。

**常见错误**

- 在函数内调用 `regexp.MustCompile`。编译是昂贵的部分；放在包级别就只在
  初始化时执行一次。`MustCompile` 在模式错误时会 panic，对于字面量来说是
  正确的——无法编译的模式是应该在启动时发现的 bug，而不是等到处理请求时。

**关键细节：** 模式请使用反引号，这样 `\s` 和 `\.` 就不需要双重转义。对于
固定子串，`strings.Contains`/`HasPrefix` 比任何正则表达式都快得多——而真正
的邮箱验证是 `net/mail.ParseAddress`。

**另见：** strings1（更廉价的工具）· stdlib5（解析输入）·
[本章](../README.md)

**参考资料**

- pkg.go.dev — regexp: https://pkg.go.dev/regexp ·
  syntax: https://pkg.go.dev/regexp/syntax
- RE2: why Go's regexp has no backtracking: https://swtch.com/~rsc/regexp/regexp1.html
