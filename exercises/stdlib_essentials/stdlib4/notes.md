## stdlib4 — 参考时间布局

```go
func parseDate(s string) (time.Time, error) {
    return time.Parse("2006-01-02", s)
}
```

**为什么可行**

- Go 用**示例**而不是 `%Y-%m-%d` 代码来表示时间格式。布局写出了参考时刻的
  样子，所以 `"2006-01-02"` 表示四位年份、两位月份、两位日期。

**底层原理**

- 参考时刻是 `Mon Jan 2 15:04:05 MST 2006`——即
  `01/02 03:04:05PM '06 -0700`，数字 1 到 7 依次出现。这就是记忆口诀：
  月 1、日 2、时 3、分 4、秒 5、年 6、时区 7。`15` 是小时 3 的 24 小时制
  形式。

**常见错误**

- 写成 `"YYYY-MM-DD"`。它是一个合法的布局——只是不包含任何参考组件，所以
  解析会失败并给出令人困惑的错误，而格式化会输出字面文本。

**关键细节：** 布局中不含时区时，`time.Parse` 假定为 UTC；`ParseInLocation`
则显式接收时区。另外绝不要用 `==` 比较时间——`time.Time` 带有单调时钟读数
和时区位置，所以请用 `Equal`、`Before`、`After`。

**另见：** stdlib7（JSON 中的零值 `time.Time`）· di2（注入时钟）·
synctest2（虚拟时间）· [本章](../README.md)

**参考资料**

- pkg.go.dev — time.Parse: https://pkg.go.dev/time#Parse ·
  Layout constants: https://pkg.go.dev/time#pkg-constants
- Go by Example — Time Formatting: https://gobyexample.com/time-formatting-parsing
