## modules4 — internal 包

```go
import "example.com/bank/ledger"

func Statement(cents int) string {
    return "Balance: " + ledger.Format(cents)
}
```

**为什么可行**

- `ledger/internal/money` 只能被以 `ledger/` 为根的树中的代码导入。
  `bank` 在该树之外，所以它要通过 `ledger.Format`——这是 `ledger` 选择
  提供的 API，它还会为透支补上 `-` 前缀，而 `money.Dollars` 从不处理这
  一点。

**底层原理**

- 该规则由 go 命令而非编译器强制执行：导入路径中只要含有 `internal`
  元素，除非导入者位于该 `internal` 目录的父目录之下，否则就会被拒绝。
  错误信息是 `use of internal package ... not allowed`。这条规则也跨模块
  生效——其他任何模块都不能导入你的 `internal` 包。

**常见错误**

- 为了让错误消失而把包移出 `internal/`。这会把一个实现细节变成公共 API，
  然后你就必须保持它稳定。这项检查正是设计在起作用：调用导出的包装
  函数，或者把父包中缺失的内容导出。

**关键细节：** 根是 internal 的**父目录**，而不是模块根。顶层的
`internal/` 由整个模块共享，而 `ledger/internal/` 只对 `ledger` 及其
子包私有——所以放置位置决定了辅助代码共享的范围。

**另见：** modules2（导入路径） · modules3（导出名字，同一思路在单个标识符
层面的版本） · [本章](../README.md)

**参考资料**

- go 命令 — 内部包：https://pkg.go.dev/cmd/go#hdr-Internal_packages
- Go 1.4 发行说明 — internal 包：https://go.dev/doc/go1.4#internalpackages
- 组织 Go 模块：https://go.dev/doc/modules/layout
