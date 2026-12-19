## errors6 — %v 切断错误链

```go
level1 := fmt.Errorf("read file: %w", ErrNotFound)
level2 := fmt.Errorf("load config: %w", level1) // 以前是 %v——断点
level3 := fmt.Errorf("startup: %w", level2)
```

**为什么可行**

- `errors.Is` 逐环遍历包装链。每一层都必须使用 `%w` 以保持链接；中间那个
  `%v` 把 `level1` 压平成纯文本，所以从 `level2` 往上再也没有可解包的内容。

**底层原理**

- `%w` 生成一个带有指向原始错误的 `Unwrap() error` 方法的错误；`%v` 调用
  `Error()` 并嵌入**字符串**。两条消息读起来完全相同——
  `"startup: load config: read file: not found"`——这让这个 bug 非常隐蔽。
  只有断言 `errors.Is` 的测试才能发现它。

**常见错误**

- 以为任意位置有一个 `%w` 就够了。链的强度取决于最弱的一环：哨兵与调用者
  之间只要有一个 `%v`，就会把它完全隐藏。

**关键细节：** `fmt.Errorf` 支持多个 `%w` 动词（Go 1.20），所以一层可以
同时包装两个原因。而当你*想要*对调用者隐藏内部错误时——不把数据库驱动的
类型泄漏到 API 中——`%v` 是有意为之的选择。

**另见：** errors2（包装基础）· errors5（`Join`）· errors3（`As` 遍历同一条
链）· [本章](../README.md)

**参考资料**

- pkg.go.dev — fmt.Errorf: https://pkg.go.dev/fmt#Errorf ·
  errors.Unwrap: https://pkg.go.dev/errors#Unwrap
- Go blog — Working with Errors in Go 1.13: https://go.dev/blog/go1.13-errors
