## modules2 — 导入路径 = 模块路径 + 目录

```go
// module example.com/shop，包位于 ./cart
import "example.com/shop/cart"
```

**为什么可行**

- 包的导入路径是 `go.mod` 中的模块路径与该包相对于模块根目录的目录拼接
  而成。`cart.go` 位于模块 `example.com/shop` 的 `./cart` 下，所以它是
  `example.com/shop/cart`。在代码中该包仍被称为 `cart`——这来自它的
  `package` 子句。

**底层原理**

- 导入路径的第一个元素不含点时（例如 `cart` 或 `fmt`），会被当作标准库
  路径处理。go 命令在 `$GOROOT/src` 下查找它，什么也找不到，然后报告
  `package cart is not in std`——它绝不会在你的模块里搜索它。

**常见错误**

- 试图使用相对导入，`import "./cart"`。模块模式下不允许相对路径；每个
  导入都是完整路径，即使是同一模块内的包之间也是如此。

**关键细节：** 目录才是单位，而不是文件。一个目录中的每个 `.go` 文件都
属于同一个包（外加其 `_test` 包），而子目录总是一个拥有自己导入路径的
独立包——磁盘上的嵌套并不意味着任何访问权限关系。

**另见：** modules1（模块路径） · [本章](../README.md)

**参考资料**

- How to Write Go Code — 从你的模块导入包：https://go.dev/doc/code#ImportingLocal
- Go Modules Reference — 模块路径：https://go.dev/ref/mod#module-path
