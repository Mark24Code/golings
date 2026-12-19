## pointers3 — 值复制，指针穿透

```go
func incValue(c Counter)   { c.N++ } // 修改副本 — 调用者不受影响
func incPointer(c *Counter) { c.N++ } // 修改调用者的 Counter
```

**为什么可行**

- Go 按值传递一切。`incValue` 收到结构体的副本，所以它的自增随调用结束而
  消失。`incPointer` 收到一个地址，所以它的自增落在调用者的内存上。
  测试对两种结果都做了断言。

**深入理解**

- 切片、映射和通道看起来打破了这条规则——函数无需指针就能改变它们的内容。
  其实并非如此：被复制的是一个指向共享数据的小头部。头部是副本，数据是共享的，
  这正是为什么在函数内部调用 `append` 不会扩展调用者的切片（它改变的是
  副本的长度）。

**常见错误**

- 以为值接收者方法可以“直接”修改。它不能，原因相同——而且在映射条目上
  调用 `*T` 方法（`m["k"].Scale(2)`）根本无法编译，因为映射条目没有地址。

**关键细节：** 经验法则——需要**修改**时用指针，**大**结构体用指针，
当值不能被复制时用指针（任何包含 `sync.Mutex` 的东西）。其他情况用值。

**另见：** pointers2 · methods1（接收者） · slices3（`append` 与头部） ·
sync1（绝不要复制互斥锁） · [本章](../README.md)

**参考资料**

- Go FAQ — When are function parameters passed by value?: https://go.dev/doc/faq#pass_by_value
- Effective Go — Pointers vs. Values: https://go.dev/doc/effective_go#pointers_vs_values
