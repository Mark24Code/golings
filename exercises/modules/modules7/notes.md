## modules7 — `go` 指令设定语言版本

```
module example.com/countdown

go 1.26.0
```

**为什么可行**

- `go` 行不是文档：它是模块编译时使用的语言版本。对整数进行
  `for i := range n` 是在 Go 1.22 引入的，所以在 `go 1.21` 下编译器会
  拒绝它，即使已安装的工具链更新。

**底层原理**

- `go build` 把 `go` 行作为 `-lang` 传给编译器。这就是为什么错误信息是
  `requires go1.22 or later (-lang was set to go1.21; check go.mod)`——
  工具链能做到，但模块尚未选择启用。
- 从 Go 1.21 起，这一行还是一个最低要求：比声明版本更旧的工具链会拒绝
  构建该模块（或者，在 `GOTOOLCHAIN=auto` 下下载更新的工具链）。单独的
  `toolchain` 指令只是*建议*使用某个工具链；它从不改变语言版本。

**常见错误**

- 升级了 Go 安装，或者添加了 `toolchain go1.26.0`，就指望新语法能编译。
  只有 `go` 行会移动语言版本。

**关键细节：** 语言语义也遵循这一行，而不仅仅是新语法——Go 1.22 的每轮
迭代循环变量只适用于声明 `go 1.22` 或更高版本的模块。提升它是一个有意的
改动；`go mod edit -go=1.26.0` 可以在不手动编辑的情况下完成。

**另见：** modules1（编写 go.mod） · modern2（对整数 range） · [本章](../README.md)

**参考资料**

- Go Modules Reference — `go` 指令：https://go.dev/ref/mod#go-mod-file-go
- Go Toolchains：https://go.dev/doc/toolchain
- Go 1.22 发行说明：https://go.dev/doc/go1.22#language
