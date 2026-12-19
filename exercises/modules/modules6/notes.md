## modules6 — 主版本后缀 /v2

```go
import "example.com/units/v2"

f, unit := units.CToF(celsius) // 包名仍然是 units
```

**为什么可行**

- 从 v2 起，主版本是模块路径的一部分：`example.com/units/v2`，正如它的
  `go.mod` 所声明、主模块所 require 的那样。导入路径以模块路径开头，所以
  导入也必须带上 `/v2`。包子句仍写着 `package units`，因此代码照常调用
  `units.CToF`。

**底层原理**

- 这就是语义导入版本化：不同的主版本拥有不同的路径，所以 go 命令把
  `example.com/units` 和 `example.com/units/v2` 当作互不相关的模块。普通
  的 `example.com/units` 在任何地方都没有被 require，因此报
  `cannot find module providing package example.com/units`。这也意味着 v1
  和 v2 可以并排链接进同一个程序。

**常见错误**

- 打 `v2.0.0` 标签却没有修改 `module` 行。go 命令会拒绝 `go.mod` 路径缺少
  `/v2` 后缀的 v2+ 版本，所以发布一个主版本意味着更新 `go.mod` 以及模块内
  每一处内部导入。

**关键细节：** v0 和 v1 从不带后缀。这条规则存在是因为新的主版本被允许
破坏兼容性（这里 `CToF` 多了一个返回值），而不同的路径能让现有导入者继续
停留在旧 API 上，直到他们主动选择迁移。

**另见：** modules5（require + replace，这里用来把 v2 指向 `./units`） ·
modules2（导入路径） · [本章](../README.md)

**参考资料**

- Go Modules Reference — 主版本后缀：https://go.dev/ref/mod#major-version-suffixes
- Go 博客 — Go Modules：v2 及以后：https://go.dev/blog/v2-go-modules
- 开发主版本更新：https://go.dev/doc/modules/major-version
