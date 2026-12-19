## unsafe2 — 零拷贝 []byte → string

```go
func bytesToString(b []byte) string {
    return unsafe.String(unsafe.SliceData(b), len(b))
}
```

**为什么可行**

- `string(b)` 会分配并复制，因为字符串不可变而切片可变——共享会让一方破坏
  另一方的契约。`unsafe.String` 构建一个直接指向切片底层数组的字符串头，
  所以转换没有成本。

**底层原理**

- `unsafe.SliceData(b)` 返回指向第一个元素的指针，`unsafe.String(ptr, len)`
  将其包装。这些构造器（Go 1.17/1.20）取代了旧的 `*reflect.StringHeader`
  转换，后者从来都不是真正安全的——头部类型不保证与运行时的布局一致。

**常见错误**

- 之后修改 `b`。字符串的内容会随之改变，破坏 map、比较和运行时都依赖的
  不变量——没有 panic，也没有竞态报告，只是之后得到错误结果。

**关键细节：** 编译器已经在一些常见场景中消除复制（`string(b)` 仅用作
map 键，或在 `range` 中）。只有在性能分析表明该转换位于热路径时才使用它，
并把它包裹在一个小型、有文档的函数后面——就像标准库那样。

**另见：** unsafe1（安全的布局查询）· strings2（字符串内部结构）·
pprof1（证明它确实重要）· [本章](../README.md)

**参考资料**

- pkg.go.dev — unsafe.String: https://pkg.go.dev/unsafe#String ·
  SliceData: https://pkg.go.dev/unsafe#SliceData
- Go 1.20 release notes: https://go.dev/doc/go1.20#unsafe
