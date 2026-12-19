## interfaces3 — 取回具体类型

```go
func describe(v any) string {
    switch x := v.(type) {
    case int:
        return fmt.Sprintf("int: %d", x)
    case string:
        return fmt.Sprintf("string: %s", x)
    default:
        return "unknown"
    }
}
```

**为什么可行**

- **类型 switch** 检查接口值内部的类型字，并在每个分支中将 `x` 绑定为具有
  正确类型的具体值。

**底层原理**

- 接口值携带 (type, data)。switch 将该类型字与每个分支比较；都不匹配时执行
  `default`。`any` 是 `interface{}` 的别名 —— 空接口，每个类型都满足它，也是
  `fmt.Println` 接受任何参数的原因。

**常见错误**

- 在类型没有保证时使用普通断言：`n := v.(int)` 在不匹配时**会 panic**。
  逗号 ok 形式则会报告失败：

```go
if n, ok := v.(int); ok { … }
```

**关键细节：**在自己的 API 中需要类型 switch 通常表明用泛型
（`generics1`）或小接口能更好地建模 —— `any` 丢弃了编译器本可检查的类型
信息。它真正适用的场景：`errors.As`、将 JSON 解码到 `any`，以及格式化。

**另见：**interfaces1 · switch1（其所对应的表达式 switch）·
errors3（`errors.As`）· generics1 · [本章](../README.md)

**参考资料**

- Go 规范 — 类型 switch：https://go.dev/ref/spec#Type_switches ·
  类型断言：https://go.dev/ref/spec#Type_assertions
- Go 之旅 — 类型 switch：https://go.dev/tour/methods/16
