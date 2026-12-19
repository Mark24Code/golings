## reflect1 — 值的 Kind

```go
func describe(x any) string {
    return reflect.TypeOf(x).Kind().String()
}
```

**为什么可行**

- `reflect.TypeOf` 把接口值转换为 `reflect.Type`，`Kind` 报告其结构类别
  ——`int`、`string`、`slice`、`map`——作为 26 个常量之一。

**底层原理**

- **Kind 不是 Type。** `type Celsius float64` 的 kind 是 `Float64`，type 是
  `Celsius`；因此按 kind 做 switch 可以一次性处理基于同一底层类型的所有
  定义类型。`Type.Name()` 给出声明的名称，`Type.String()` 给出带包限定的
  名称。

**常见错误**

- 调用 `reflect.TypeOf(nil)`，它返回一个**nil** `Type`——因此 `.Kind()` 会
  panic。任何从外部接收 `any` 的代码都需要这个保护。

**关键细节：** 反射是编译器的最后手段，也是你的最后手段。“这是哪个具体
类型？”通常用 type switch（`interfaces3`）；“在许多类型上使用同一算法”
用泛型。反射用于必须对其从未见过的类型工作的代码——编码器、ORM、`fmt`。

**另见：** reflect2（遍历字段）· interfaces3（type switch）·
generics1 · stdlib1（`encoding/json` 中的反射）· [本章](../README.md)

**参考资料**

- Go blog — The Laws of Reflection: https://go.dev/blog/laws-of-reflection
- pkg.go.dev — reflect.Kind: https://pkg.go.dev/reflect#Kind
