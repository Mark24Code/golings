## modules11 — Vendoring（依赖本地化）

```
$ go mod vendor
```

```
# vendor/modules.txt
# example.com/slug v0.0.0 => ./slug
## explicit; go 1.26.0
example.com/slug
# example.com/slug => ./slug
```

**为什么可行**

- `go mod vendor` 把构建需要的包复制到 `vendor/`，并写出
  `vendor/modules.txt`，即每个包来自哪个模块版本的清单。一旦它与
  `go.mod` 重新一致，构建就会从 `vendor/` 读取 `slug`。

**底层原理**

- 当 `vendor/` 存在且 `go.mod` 声明 go 1.14 或更高时，`go` 命令就如同
  设置了 `-mod=vendor`：它从 `vendor/` 构建，绝不触碰模块缓存或网络。
  使用之前，它会对照 `go.mod` 检查 `modules.txt`——每条显式的 `require`
  和 `replace` 都必须记录在其中——如果两者不一致，就会中止并报
  `inconsistent vendoring`。

**常见错误**

- 添加或提升 `require` 后，不重新 vendoring 就提交。每次修改 `go.mod`
  都需要再运行一次 `go mod vendor`；`-mod=mod` 只能为一条命令绕过检查，
  并不是修复办法。

**关键细节：** vendoring 用仓库体积换取自包含的构建——对隔离网络或需要
审计的构建很有用。大多数项目改用模块代理加 `go.sum`；只有当你需要把副本
放进仓库时才使用 vendor。

**另见：** modules5（`replace` 到本地路径） · modules10（`go mod tidy`） ·
[本章](../README.md)

**参考资料**

- Go Modules Reference — Vendoring：https://go.dev/ref/mod#vendoring
- Go Modules Reference — `go mod vendor`：https://go.dev/ref/mod#go-mod-vendor
- Go 1.14 发行说明 — Go 命令：https://go.dev/doc/go1.14#go-command
