## context3 — 请求作用域的值

```go
type ctxKey string
const userKey ctxKey = "user"

ctx := context.WithValue(context.Background(), userKey, "alice")
u, ok := ctx.Value(userKey).(string) // "alice", true
```

**为什么可行**

- `context.WithValue` 附加一个键/值，调用链下方的任何函数都可以用
  `ctx.Value(key)` 读取它。缺失的键返回 `nil`，所以逗号-ok 断言会回退到
  `"anonymous"`。

**底层原理**

- `WithValue` 不修改任何东西；它向一条链表中前插一个不可变节点。`Value` 用
  `==` 比较键，沿那条链走向根，所以查找在附加值的数量上是线性的——对于少量
  请求作用域项没问题，但作为通用存储是错的。

**常见错误**

- 使用裸 `string` 作为键。键的比较包含**类型**，所以未导出的
  `type ctxKey string` 不会与另一个同样选择了 `"user"` 的包冲突——而两个使用
  普通字符串的包会悄悄互相覆盖。未导出的键类型让冲突不可能发生。

**关键细节：** 把跨越 API 边界、由中间件提供的请求作用域数据放进 context——
追踪 ID、已认证的用户、请求日志记录器。绝不要把函数的真正输入放进去：一个行为
依赖其签名中不可见的值的函数无法被正确调用。始终使用逗号-ok 断言；值可能合法
地不存在。

**另见：** context1（取消）· httpsrv4（附加值的中间件）·
logingest7（请求作用域的 `slog` 日志记录器）· [context 章节](../README.md)

**参考资料**

- pkg.go.dev — context.WithValue: https://pkg.go.dev/context#WithValue
- Go 博客 — Contexts 与结构体: https://go.dev/blog/context-and-structs
- Go 博客 — Context: https://go.dev/blog/context
