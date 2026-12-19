## modules3 — 导出标识符

```go
type Reading struct {
    Celsius float64
}

func Fahrenheit(r Reading) float64 {
    return r.Celsius*9/5 + 32
}
```

**为什么可行**

- 当标识符的第一个字符是大写字母时，它就是导出的——对导入者可见。这
  适用于包级的一切，也适用于结构体字段和方法，所以函数和 `Celsius` 字段
  都需要大写，`temp.Reading{Celsius: 100}` 才能在包外编译。

**底层原理**

- 声明 `package temp_test` 的测试文件会被编译成一个独立的包，它像其他
  任何客户端一样导入 `temp`。它只能看到导出的 API——这正是重点：它测试
  的是用户得到的接口。同一目录中声明 `package temp` 的文件则能看到一切。

**常见错误**

- 重命名了声明却漏掉了一处使用。可见性就是名字本身，所以
  `celsius` → `Celsius` 是对包内每一处引用的重命名；编译器会把遗漏的地方
  列为未定义。

**关键细节：** “大写”指的是 Unicode 类别 Lu。以 `_` 开头或以无大小写的
字母（比如 CJK 字符）开头的名字永远无法导出。导出一个类型并不会导出它的
字段：结构体可以是公开的，同时所有字段保持私有，调用方只能通过你提供的
函数来构造它。

**另见：** modules2 · functions1（大小写作为访问控制） · structs1 · [本章](../README.md)

**参考资料**

- Go 规范 — 导出标识符：https://go.dev/ref/spec#Exported_identifiers
- go 命令 — 测试包：https://pkg.go.dev/cmd/go#hdr-Test_packages
- Effective Go — 命名：https://go.dev/doc/effective_go#names
