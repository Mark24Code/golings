## pointers2 — 通过指针修改结构体

```go
func deposit(a *Account, amount int) {
    a.Balance += amount
}

acc := Account{Balance: 100}
deposit(&acc, 50) // acc.Balance == 150
```

**为什么可行**

- `*Account` 给函数的是调用者的账户而不是副本，所以
  `a.Balance += amount` 会更新原始账户。

**深入理解**

- 在指针上访问 `a.Balance` 属于**自动解引用**：编译器会把它改写为
  `(*a).Balance`。显式写法是合法的，但永远不会有人这么写。同样的便利也
  反向适用于方法调用——在可寻址的值上调用 `acc.Withdraw()` 会变成
  `(&acc).Withdraw()`。

**常见错误**

- 下意识地取指针“以避免复制”。对于小结构体，复制比堆分配和指针带来的
  间接访问更便宜。当你需要**修改**时，或者结构体确实很大时，才使用指针。

**关键细节：** 在 Go 中从函数返回 `&local` 是安全的。逃逸分析会把任何
地址生命周期超过调用的值移到堆上——可以用 `go build -gcflags='-m'` 检查，
它会输出 `moved to heap: …`。

**另见：** pointers3（无法修改的副本） · methods1（指针接收者） ·
structs1 · [本章](../README.md)

**参考资料**

- Go spec — Selectors: https://go.dev/ref/spec#Selectors
- Go FAQ — stack or heap: https://go.dev/doc/faq#stack_or_heap
