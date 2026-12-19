## methods1 — 值接收者 vs 指针接收者

```go
func (r Rectangle) Area() float64 { return r.Width * r.Height }

func (r *Rectangle) Scale(factor float64) {
    r.Width *= factor
    r.Height *= factor
}
```

**为什么可行**

- `Area` 只读取，所以用**值接收者**——它作用于副本。`Scale` 必须改变
  调用方的矩形，所以用**指针接收者**，它持有地址。

**底层原理**

- 对变量调用 `r.Scale(2)` 会编译为 `(&r).Scale(2)`：当值**可寻址**时，
  编译器会替你取地址。它无法对映射条目、函数返回值或字面量这样做——
  `Rectangle{3,4}.Scale(2)` 无法编译。

**常见错误**

- 以为值能满足方法使用指针接收者的接口。它不能：指针接收者方法只在
  `*T` 的方法集中，所以 `var s Scaler = Rectangle{}` 会以
  *"method Scale has pointer receiver"* 失败。应传 `&Rectangle{}`。

**关键细节：** 每个类型选定一种接收者形式并坚持。混合接收者会让方法集
规则在远离声明处的代码里伤人——而且持有 `sync.Mutex` 的类型使用值接收者
会复制锁。

**另见：** methods2（非结构体上的方法） · pointers3（副本 vs 地址） ·
interfaces1（方法集是针对什么检查的） · [本章](../README.md)

**参考资料**

- Go 规范 —— 方法集：https://go.dev/ref/spec#Method_sets
- Go 代码评审意见 —— 接收者类型：https://go.dev/wiki/CodeReviewComments#receiver-type
