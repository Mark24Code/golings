## modules8 — 空白导入与 init

```go
import (
    "fmt"

    "example.com/notify/sender"
    _ "example.com/notify/sender/email"
)
```

**为什么可行**

- `email` 在自己的 `init` 函数中把自己注册到 `sender`，而 `init` 只对
  属于程序的包运行。空白导入 `_` 仅为了这个副作用把包链接进来——不绑定
  任何名字，所以“导入了但未使用”的规则不会触发。

**底层原理**

- 初始化顺序是依赖先行：先建立 `sender` 的包级 `registry` 映射，然后
  `email.init` 向其中注册，最后是 `notify`——全都在测试调用 `Send` 之前
  完成。在一个包内部，变量在任何 `init` 之前初始化，多个 `init` 函数按
  源码顺序运行。

**常见错误**

- 以为只要包位于模块中就会自动注册。仅仅在模块树里是不够的；如果没有任何
  地方导入它，链接器就永远看不到它，查找会悄悄失败
  （`no sender registered for "email"`）。

**关键细节：** 这就是 `database/sql` 驱动模式——`import _ "github.com/lib/pq"`
让 `sql.Open("postgres", …)` 能工作，因为该驱动在它的 `init` 中调用了
`sql.Register`。把空白导入放在 `main`（或唯一选择该驱动的包）中，不要
放在可复用的库里，这样由调用方决定链接什么。

**另见：** modules2（导入路径） · modules3（导出名字——email 不导出任何
东西） · [本章](../README.md)

**参考资料**

- Go 规范 — 包初始化：https://go.dev/ref/spec#Package_initialization
- Effective Go — 为副作用而导入：https://go.dev/doc/effective_go#blank_import
- pkg.go.dev — database/sql `Register`：https://pkg.go.dev/database/sql#Register
