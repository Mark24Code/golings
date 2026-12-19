## di3 — 构造函数注入

```go
type Greeter struct {
    store Store // 字段是接口，而非具体类型
}

func (g Greeter) Greet(name string) string {
    g.store.Save(name)
    return "Hi, " + name
}
```

**为什么可行**

- 依赖在构建 `Greeter` 时提供，并作为接口字段保存，因此每个方法都能使用它。
  测试构造 `Greeter{store: &memStore{}}`；生产环境传入真实的 store。一条代码
  路径，两个协作者。

**底层原理**

- 替换取决于字段的**类型**。声明 `store *postgres.DB` 能编译却毫无意义 ——
  没有其他实现可以赋给它。正是接口形成了这条接缝。

**常见错误**

- 构造函数主动去获取依赖而非接收依赖：`NewGreeter()` 在内部调用
  `postgres.New(...)`。那是原问题披上构造函数的外衣 —— 依赖仍然被写死，只是
  下移了一层。

**关键细节：**在**使用** `Store` 的包中定义它，只列出该包使用的方法。
“接受接口，返回结构体” —— 实现返回具体类型，并可以自由地拥有五十个无人
依赖的其他方法。

**另见：**di1 · di2 · mock1 / mock2（在这里被注入的替身）·
interfaces1（隐式满足）· [本章](../README.md)

**参考资料**

- Go 代码评审意见 — 接口：https://go.dev/wiki/CodeReviewComments#interfaces
- Effective Go — 接口：https://go.dev/doc/effective_go#interfaces
