## di2 — 注入 Clock

```go
func Greeting(c Clock) string {
    if c.Now().Hour() < 12 {
        return "Good morning"
    }
    return "Good evening"
}
```

**为什么可行**

- 函数从注入的 `Clock` 读取时间，而不是自己调用 `time.Now()`，因此测试可以
  提供 `fixedClock{t: …}` 并固定小时数。生产环境传入一个委托给 `time.Now`
  的时钟。

**底层原理**

- `Clock` 只有一个方法，测试替身只有三行且使用**值**接收者 —— 无需记录任何
  字段，因此不需要指针。生产实现同样小：`type realClock struct{}` 加上
  `func (realClock) Now() time.Time { return time.Now() }`。

**常见错误**

- 在业务逻辑中调用 `time.Now()` 并在外围进行测试 —— 一个上午全通过、午饭后
  失败的套件，或者用与被测代码相同的调用来计算期望值，结果什么也没断言。

**关键细节：**同样的包装技巧覆盖每个非确定性依赖：`rand`、UUID、
`os.Getenv`、文件系统。对于*并发的*依赖时间的代码，现在有更好的工具 ——
`testing/synctest`（synctest1）让真实的 `time` 包运行在假时钟上，无需注入。

**另见：**di1 · di3 · synctest2（虚拟时间）· mock2（预设结果）·
[本章](../README.md)

**参考资料**

- pkg.go.dev — time.Time：https://pkg.go.dev/time#Time
- Learn Go with Tests — 依赖注入：https://quii.gitbook.io/learn-go-with-tests/go-fundamentals/dependency-injection
