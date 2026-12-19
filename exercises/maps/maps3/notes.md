## maps3 — 缺失的键返回零值

```go
phone := phoneBook["Ana"]        // 之前是 "Anna" —— 拼写错误，不是报错
phoneBook["Laura"] = "+11 99 98 97"
phone := phoneBook["Laura"]
```

**为什么可行**

- 读取不存在的键永远不会失败：它会产生值类型的零值，所以拼错的
  `"Anna"` 静默产生了 `""`，只有测试发现了。修正键名——并在读取
  `"Laura"` 之前插入她——就能让两次查找都返回真实的号码。

**底层原理**

- 查找会对键做哈希，找到桶，并用 `==` 比较键。未命中没有失败通道
  可供报告，所以运行时返回值 `V` 的零值——与存储的零值给出的结果
  相同。双返回值形式的存在正是为了区分它们。

**常见错误**

- 用 `if m[k] == ""` 来判断不存在。对于存储了空值的键，这个条件
  同样为真。正确的形式是逗号-ok：

```go
if phone, ok := phoneBook["Ana"]; ok { … }
```

**关键细节：** 同样的不对称性使 `map[string]bool` 成为一个干净的
集合——那里不存在和 `false` 含义相同，所以 `if set[k]` 无需
逗号-ok 就能正确读取。

**另见：** maps1 · variables3（零值） · safety2（`sync.Map` 的
`Load` 返回同样的二元组） · [本章](../README.md)

**参考资料**

- Go 博客 —— Go 映射实战：https://go.dev/blog/maps
- Go 规范 —— 索引表达式：https://go.dev/ref/spec#Index_expressions
