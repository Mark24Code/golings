## arrays2 — 每个元素共享同一种类型

```go
names := [4]string{"John", "Maria", "Carl", "Peter"}
```

**为什么可行**

- `[4]string` 表明每个元素都是 `string`。字面量 `10` 是数字，
  Go 不做强制转换，所以混合版本会失败并报
  `cannot use 10 (untyped int constant) as string value`。

**底层原理**

- 数组是 `N` 个大小相同元素的连续块——这正是
  让 `a[i]` 成为一次地址计算的原因。混合类型将没有固定的
  步长和固定的元素大小，所以这个限制是结构性的，而不是
  风格性的。

**常见错误**

- 为了容纳混合值而用 `[]any`。它能编译，但之后每次读取
  都需要类型断言，编译器也不再帮你。带具名字段的
  结构体几乎总是数据真正的样子。

**关键细节：** 数组是**值**。`b := a` 复制全部四个字符串，
把它传给函数也会复制——不像切片会共享其
底层数组。

**另见：** arrays1（索引）· structs1（混合字段，具名）·
slices1 · [章节](../README.md)

**参考资料**

- Go 语言规范 — 数组类型：https://go.dev/ref/spec#Array_types
- Go by Example — 数组：https://gobyexample.com/arrays
