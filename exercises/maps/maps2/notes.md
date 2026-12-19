## maps2 — 用字面量构建映射

```go
func ages() map[string]int {
    return map[string]int{
        "John": 30,
        "Ana":  21,
    }
}
```

**为什么可行**

- 复合字面量在一个表达式中写明完整类型及其条目，所以映射会同时
  分配并填充。`map{}` 缺少键类型和值类型，它们是类型名称的一部分。

**常见错误**

- 漏掉最后一项末尾的逗号。Go 的格式化工具会把每一项放在单独一行，
  每一行——包括最后一行——在右花括号之前都需要逗号，否则构建失败。

**关键细节：** 对于固定的一组条目，字面量是合适的选择；
`make(map[K]V, hint)` 用于在运行时填充的映射，其中提示会预分配桶
并减少重新哈希。值可以是任何类型，包括另一个映射
（`map[string]map[string]int`）或结构体。

**另见：** maps1（`make`） · maps3（读回值） · mapspkg1（`maps.Keys`） ·
[本章](../README.md)

**参考资料**

- Go 规范 —— 复合字面量：https://go.dev/ref/spec#Composite_literals
- Go by Example —— 映射：https://gobyexample.com/maps
