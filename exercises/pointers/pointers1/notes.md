## pointers1 — 通过指针写入

```go
func double(p *int) {
    *p = *p * 2
}

n := 21
double(&n) // n 现在是 42
```

**为什么可行**

- `&n` 传递的是 `n` 的**地址**。函数内部，右边的 `*p` 读取该地址上的值，
  左边的 `*p` 向该地址写入——所以调用者的变量发生了改变。

**深入理解**

- Go 按值传递一切，包括指针：`double` 得到的是*地址*的副本，这已经足够，
  因为两个副本指向同一块内存。机制就是这样——Go 语言中没有按引用传递。

**常见错误**

- 给 `p` 赋值而不是给 `*p` 赋值。`p = &other` 只会重新绑定指针的局部副本，
  调用者什么也看不到。解引用才是真正穿透过去的方式。

**关键细节：** 指针的零值是 `nil`，解引用它会触发 panic：
`invalid memory address or nil pointer dereference`。Go 中没有指针运算——
`p+1` 无法编译，这消除了一整类内存 bug。

**另见：** pointers2（结构体） · pointers3（值参数 vs 指针参数） ·
unsafe1（确实存在指针运算的地方） · [本章](../README.md)

**参考资料**

- Go spec — Address operators: https://go.dev/ref/spec#Address_operators
- Go FAQ — pass by value: https://go.dev/doc/faq#pass_by_value
