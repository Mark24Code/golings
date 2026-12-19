## modules9 — go.work 工作区

```
go 1.26.0

use (
    ./app
    ./greet
)
```

**为什么可行**

- 在 `use` 中列出的每个模块都会成为工作区的主模块。`app` 仍然写着
  `require example.com/greet v1.0.0`，但在工作区内，本地的 `./greet` 会
  优先于任何版本，因此 `greet.Formal`——v1.0.0 并没有它——能够解析。

**底层原理**

- `go` 命令从当前目录向上查找来找到 `go.work`，就像对 `go.mod` 那样。
  如果只列出 `./app`，greet 就是普通依赖，而在 `GOPROXY=off` 下，设置
  阶段查找 v1.0.0 会失败。
- `go work init ./app` 创建该文件，`go work use ./greet` 添加一个模块
  （`go work use -r .` 会添加一个目录下的所有模块）。

**常见错误**

- 改为在 `app/go.mod` 中使用 `replace`。它在本地能用，但会随 `app` 交付
  给所有构建它的人。`go.work` 把覆盖保留在你的机器上；`GOWORK=off` 可以
  为一次性构建关掉它。

**关键细节：** 库通常不提交 `go.work`——CI 和用户应当基于 `go.mod` 中的
版本构建，而不是你的检出布局。只有当仓库确实是一个工作区（作为一个单元
构建的 monorepo）时才提交它。

**另见：** modules5（`replace` 到本地路径） · [本章](../README.md)

**参考资料**

- Go Modules Reference — 工作区：https://go.dev/ref/mod#workspaces
- Go Modules Reference — `go work use`：https://go.dev/ref/mod#go-work-use
- 教程 — 多模块工作区入门：https://go.dev/doc/tutorial/workspaces
- Go 博客 — 熟悉工作区：https://go.dev/blog/get-familiar-with-workspaces
