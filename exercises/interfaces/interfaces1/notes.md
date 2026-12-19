## interfaces1 — 满足性是隐式的

```go
func (r Rectangle) Area() float64 { return r.W * r.H }
func (c Circle) Area() float64    { return math.Pi * c.R * c.R }

// 两者现在都满足：type Shape interface { Area() float64 }
```

**为什么可行**

- `Shape` 列出了一个方法。任何拥有 `Area() float64` 方法的类型都满足它 ——
  没有 `implements` 关键字，没有声明关系。`totalArea` 随后对每个元素调用
  `Area`，而无需知道它持有的具体类型。

**底层原理**

- 接口值是两个字：指向类型信息的指针（携带方法表）和指向数据的指针。
  `s.Area()` 在该表中查找方法并用数据指针调用它 —— 动态分派，一次间接寻址。

**常见错误**

- 把接口定义在实现旁边。Go 的约定恰恰相反：**使用方**声明它需要的接口，而
  实现返回具体类型。“接受接口，返回结构体” —— 这让接口保持小巧，并允许早于
  你的类型也能满足它。

**关键细节：**小巧才是重点。`io.Reader` 只有一个方法，却是 Go 中复用最多的
类型；拥有六个方法的接口难以满足，在测试中也更难伪造。

**另见：**interfaces2（`Stringer`）· interfaces3（取回类型）·
methods1（方法集）· mock1（为何小接口易于测试）·
[本章](../README.md)

**参考资料**

- Go 规范 — 接口类型：https://go.dev/ref/spec#Interface_types
- Go 代码评审意见 — 接口：https://go.dev/wiki/CodeReviewComments#interfaces
