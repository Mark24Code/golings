## range2 — 遍历映射

```go
for name, phone := range phoneBook {
    fmt.Printf("%s has the %s phone\n", name, phone)
}
```

**为什么可行**

- 在映射上，`range` 产生的是**键和值**，而不是索引和元素。只用一个
  变量就只得到键：`for name := range phoneBook`。

**底层原理**

- 迭代从**随机选择的桶和偏移**开始，所以同一个程序每次运行的顺序
  都不同。这种随机化是有意添加的，这样任何人都无法依赖一个实现
  可以随意改变的顺序。

**常见错误**

- 在测试中打印映射并对输出做断言。它在本地通过，但最终会失败。
  当顺序重要时，收集键并排序：

```go
for _, k := range slices.Sorted(maps.Keys(m)) { … }   // Go 1.23
```

**关键细节：** 迭代期间删除条目是安全的——尚未到达的条目就不会
被产生。迭代期间添加则是未定义的：新条目可能被访问，也可能不被
访问。

**另见：** range1（切片） · maps3（逗号-ok） · mapspkg1（`maps.Keys`） ·
[本章](../README.md)

**参考资料**

- Go 规范 —— 带 range 子句的 for 语句：https://go.dev/ref/spec#For_range
- Go 博客 —— Go 映射实战：https://go.dev/blog/maps
