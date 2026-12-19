## modules10 — go mod tidy

```
$ go mod tidy
```

```
require example.com/table v0.0.0

require example.com/pad v0.0.0 // indirect
```

**为什么可行**

- `go mod tidy` 读取模块中的每一处导入（包括测试，覆盖所有平台），并
  重写 `go.mod` 以匹配：移除无人导入的 `oldfmt`，添加 `table` 需要的
  `pad`。

**底层原理**

- `pad` 被标记为 `// indirect`，因为本模块中没有任何包导入它。从 go 1.17
  起，`go.mod` 会列出构建中提供某个包的每个模块，无论直接与否——这正是
  让 `go` 命令能够修剪模块图、并跳过加载无关依赖的 `go.mod` 文件的原因。
- tidy 还会补上缺失的 `go.sum` 条目并移除过时的条目。

**常见错误**

- 手动编辑 `require` 行。很容易漏掉间接依赖或校验和；tidy 从代码推导出
  这两者，从不会遗忘。

**关键细节：** `go mod tidy -diff`（Go 1.23）不做任何改动，将需要的编辑
以 diff 形式打印出来，如果有任何改动则以非零状态退出——这是一个现成的
CI 检查，也正是本练习测试运行的东西。注意 tidy 不会动 `replace` 指令：
未使用的 `oldfmt` 替换会保留下来。

**另见：** modules5（`require` + `replace`） · modules9（工作区） · [本章](../README.md)

**参考资料**

- Go Modules Reference — `go mod tidy`：https://go.dev/ref/mod#go-mod-tidy
- Go Modules Reference — 模块图修剪：https://go.dev/ref/mod#graph-pruning
- Go 1.23 发行说明 — Go 命令：https://go.dev/doc/go1.23#go-command
