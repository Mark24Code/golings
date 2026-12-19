## enums1 — iota 为常量块编号

```go
type Weekday int

const (
    Sunday Weekday = iota // 0
    Monday                // 1 — 重复上一行的表达式
    Tuesday               // 2
    Wednesday
    Thursday
    Friday
    Saturday              // 6
)
```

**为什么可行**

- 没有 `= …` 的 `const` 行会**重复上一行的表达式**，而 `iota` 是
  该行在块中的索引。因此顶部的一个 `= iota` 会自动为后续每个名字编号。

**底层原理**

- `iota` 数的是 **ConstSpec 行**，而不是常量，并且在每个 `const` 块中重置为 0——
  不是每个文件或每个包。这就是为什么 `A, B = iota, iota` 会给两者都赋值为 0，
  以及为什么移位技巧能奏效：连续行上的
  `KB = 1 << (10 * iota)` 会得到 KB、MB、GB。

**常见错误**

- 事后重排或插入名字。插入点之后的每个值都会悄无声息地重新编号——
  在内存中无伤大雅，但如果这些数字被写入数据库或网络格式就会造成损坏。
  对于需要持久化的值，请显式指定数字。

**关键细节：** `type Weekday int` 才让它不只是具名的 int——普通的 `int`
变量无法传给期望 `Weekday` 的位置。不过无类型常量仍然可以自由转换，
所以 `schedule(3)` 能编译；编译器不做范围检查，`Weekday(42)` 也是合法值。

**另见：** enums2（`String()`）· typealias1（为什么具名类型是独立的）·
switch3 · [章节](../README.md)

**参考资料**

- Go 语言规范 — Iota：https://go.dev/ref/spec#Iota
- Effective Go — 常量：https://go.dev/doc/effective_go#constants
