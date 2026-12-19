## mapspkg1 — maps.Clone

```go
func withDefault(settings map[string]string) map[string]string {
    cp := maps.Clone(settings)
    cp["theme"] = "dark"
    return cp
}
```

**为什么可行**

- `cp := settings` 复制的是**指向同一哈希表的指针**，所以通过 `cp` 写入
  会修改调用者的映射。`maps.Clone` 分配一个新表并
  复制条目，给出真正独立的映射。

**底层原理**

- 映射值是指向运行时结构的指针，这就是为什么映射参数是
  共享句柄而不是快照。与切片不同——切片至少 `append` 碰不到调用者——对
  映射参数的每次写入在外部都可见。

**常见错误**

- 以为 `Clone` 是深拷贝。它是**浅拷贝**：克隆一个 `map[string][]int`，
  两个映射指向相同的切片，所以通过其中一个追加会通过
  另一个看到。嵌套复制需要你自己做。

**关键细节：** `maps.Clone(nil)` 返回 `nil`，读取没问题，写入会 panic。
如果输入可能为 nil 且结果必须可写，就在克隆返回 nil 时
`make`。

**另见：** mapspkg2（`DeleteFunc`）· maps1（映射基础）· slices3（同样的
共享，低一层）· [章节](../README.md)

**参考资料**

- pkg.go.dev — maps.Clone：https://pkg.go.dev/maps#Clone
- Go 博客 — Go maps in action：https://go.dev/blog/maps
