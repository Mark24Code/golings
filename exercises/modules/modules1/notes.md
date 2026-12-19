## modules1 — module 指令

```text
// go.mod
module example.com/hello

go 1.26.0
```

**为什么可行**

- 模块是一棵包树，根目录下有一个 `go.mod`，而 `module` 行给它命名。该
  模块路径是树中每个包的导入前缀：根目录中的包被导入为
  `example.com/hello`，所以测试里的导入现在能解析到这个目录。

**底层原理**

- go 命令从当前目录向上查找最近的 `go.mod` 来找到主模块。没有
  `module` 行的 `go.mod` 会在加载任何包之前就被直接拒绝
  （`missing module declaration`），因为没有路径可用于映射导入。

**常见错误**

- 在工具链可以代劳的情况下手写该文件。
  `go mod init example.com/hello` 会创建带有 module 行和适用于你工具链的
  `go` 行的 `go.mod`；`go mod edit -module=...` 可以重命名已有的模块。

**关键细节：** 对于你会发布的模块，该路径也是 go 命令下载它的地址
（`github.com/you/repo`），所以请将其选为仓库 URL。`example.com` 保留给
示例使用，永远不会被拉取，因此对像这样的本地代码是安全的。

**另见：** [本章](../README.md)

**参考资料**

- Go Modules Reference — module 指令：https://go.dev/ref/mod#go-mod-file-module
- Go Modules Reference — go mod init：https://go.dev/ref/mod#go-mod-init
- 教程 — 创建一个 Go 模块：https://go.dev/doc/tutorial/create-module
