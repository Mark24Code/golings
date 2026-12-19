## methods2 — 任意命名类型上的方法

```go
type Celsius float64

func (c Celsius) Fahrenheit() float64 {
    return float64(c)*9/5 + 32
}
```

**为什么可行**

- 接收者可以是**包中定义的任意类型**，不只是结构体。`Celsius` 的底层
  类型是 `float64`，所以转换接收者就能恢复普通的算术运算。

**底层原理**

- 转换是必需的，因为 `Celsius` 是一个**不同的类型**，而不是别名——
  表示相同，身份不同，不会隐式混用。转换本身不生成代码；它只是告诉
  编译器你是故意的。

**常见错误**

- 跳过转换直接写 `c*9/5 + 32`。这实际上能编译（无类型常量会采用
  `Celsius`），但结果是 `Celsius`，无法满足 `float64` 返回值——错误
  出现在 `return` 处，离原因差一步。

**关键细节：** 这个模式在标准库中随处可见——`time.Duration` 是带方法
的命名 `int64`，`http.HandlerFunc` 是带方法的命名*函数*类型。你不能为
其他包的类型附加方法；请先围绕它定义你自己的类型。

**另见：** methods1（接收者选择） · typealias1（为什么需要转换） ·
typealias2（同一类型上的 `String()`） · [本章](../README.md)

**参考资料**

- Go 规范 —— 方法声明：https://go.dev/ref/spec#Method_declarations
- pkg.go.dev —— time.Duration：https://pkg.go.dev/time#Duration
