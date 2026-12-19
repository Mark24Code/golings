## unsafe1 — Offsetof 报告布局

```go
func offsetOfC() uintptr {
    return unsafe.Offsetof(Record{}.C)
}
```

**为什么可行**

- `unsafe.Offsetof` 报告字段在其结构体内的字节偏移。它是编译期求值的
  **常量表达式**——没有反射、没有分配、完全没有运行时开销。

**底层原理**

- 对于 `struct{ A byte; B int64; C int32 }`，答案是 16 而不是 9：`B` 需要
  8 字节对齐，所以 `A` 后面有 7 个填充字节。编译器**不会重排字段**，所以
  声明顺序决定大小——重排为 `B, C, A` 会让这个结构体从 24 字节变成 16 字节。

**常见错误**

- 以为 `unsafe.Sizeof` 包含字段所指向的数据。并非如此：对于切片字段，它是
  24 字节的头部，而不是元素。字符串、map 和指针也是如此。

**关键细节：** 这是 `unsafe` 中唯一没有危险的一角——三个布局函数
（`Sizeof`、`Offsetof`、`Alignof`）只计算数字。当结构体存在数百万个副本时，
配合 `go vet` 的 `fieldalignment` 检查使用它们；否则可以忽略。

**另见：** unsafe2（有风险的惯用法）· structs1（字段布局）·
pprof2（测量内存）· [本章](../README.md)

**参考资料**

- pkg.go.dev — unsafe.Offsetof: https://pkg.go.dev/unsafe#Offsetof
- Go spec — Package unsafe: https://go.dev/ref/spec#Package_unsafe
