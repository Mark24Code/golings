## typealias2 — 定义类型可以携带方法

```go
func (c Celsius) String() string {
    return fmt.Sprintf("%g°C", float64(c))
}

fmt.Sprint(Celsius(25)) // "25°C"
```

**为什么可行**

- 方法可以声明在**本包中定义的**任何类型上，所以 `Celsius` 得到一个
  `String()`，从而满足 `fmt.Stringer`——正是它让 `fmt.Sprint` 打印 `25°C`。

**深入理解**

- 里面的 `float64(c)` 不是装饰。格式化接收者本身
  （`fmt.Sprintf("%v", c)`）会再次调用 `String()`，而它又会格式化 `c`——
  无限递归最终导致 `stack overflow`。转换到底层类型可以打破循环。

**常见错误**

- 试图在别名上做同样的事。`type MyTime = time.Time` 命名的是 *time 的*类型，
  而方法只能声明在本地定义的类型上——所以别名没有地方挂载行为。

**关键细节：** 挂载方法是定义类型而不是别名类型的主要原因。`time.Duration`
（命名的 `int64`）和 `http.HandlerFunc`（命名的函数类型）正是标准库在做这件事。

**另见：** typealias1（独立性） · typealias3（别名） ·
interfaces2（`Stringer`） · enums2 · [本章](../README.md)

**参考资料**

- Go spec — Method declarations: https://go.dev/ref/spec#Method_declarations
- pkg.go.dev — fmt.Stringer: https://pkg.go.dev/fmt#Stringer
