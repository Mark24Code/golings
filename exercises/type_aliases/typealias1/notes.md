## typealias1 — 定义类型是新的类型

```go
type Celsius float64

var boiling Celsius = 100
fmt.Printf("%.0f°F\n", toFahrenheit(float64(boiling))) // 显式转换
```

**为什么可行**

- `Celsius` 和 `float64` 共享表示但却是**不同的类型**，所以在期望后者的地方
  传递前者会失败。`float64(boiling)` 在调用处显式转换。

**深入理解**

- 该转换**不生成任何代码**——位模式完全相同。它的存在完全是为了让编译器能够
  检查意图，这就是全部的权衡：零运行时成本，在源码中可见。

**常见错误**

- 以为新类型会继承方法。定义类型一开始具有**空方法集**：
  `type MyTime time.Time` 没有 `time.Time` 的任何方法，只有它的布局。

**关键细节：** 这样就能在编译期阻止单位混淆——`UserID` vs
`OrderID`、`Celsius` vs `Fahrenheit`，底层都是 `int` 和 `float64`。漏网之处：
无类型常量仍然可以自由转换，所以 `var c Celsius = 100` 不需要转换，
字面量错误仍然能溜过去。

**另见：** typealias2（类型上的方法） · typealias3（真正的别名） ·
methods2 · enums1 · [本章](../README.md)

**参考资料**

- Go spec — Type definitions: https://go.dev/ref/spec#Type_definitions
- Go spec — Conversions: https://go.dev/ref/spec#Conversions
