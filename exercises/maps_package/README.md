# maps 包

`maps` 包（Go 1.21 引入，1.23 扩展）是 `slices` 的映射对应物：
用于整映射操作的泛型辅助函数，这些操作以前人人都要手写——
克隆、比较、批量删除，以及遍历键和值。

注意名称冲突。本章讲的是**标准库包** `maps`；课程前面讲的 `maps` *主题*
是关于内置的 `map[K]V` 类型。它们是不同的东西，只是同一个词。

## 1. `maps.Clone`：因为赋值不会复制

```go
cp := settings           // 不是复制 — 两个名字，一个映射
cp := maps.Clone(settings)  // 独立的浅拷贝
```

映射值是一个**指向运行时哈希表的指针**。赋值只复制这个指针，
所以通过任一名字写入都会通过另一个看到——这就是 `mapspkg1`，
其中一个“复制后添加默认值”的函数会悄无声息地修改调用者的映射。

`Clone` 是浅拷贝：新映射有自己的表，但值是原样复制。克隆一个
`map[string][]int`，两个映射共享相同的切片，所以通过其中一个追加
仍然会通过另一个看到。深拷贝是你自己的事。

同一条规则也会咬到**任何接收映射并写入它的函数**。映射参数是一个共享
句柄，而不是快照——不像切片，切片至少 `append` 碰不到调用者。

## 2. `maps.DeleteFunc`：一趟代替两趟

以前在 range 时删除需要两步，因为安全的模式是先收集键：

```go
var expired []string
for k, v := range m {
    if v <= 0 { expired = append(expired, k) }
}
for _, k := range expired { delete(m, k) }
```

`mapspkg2` 用下面这一行取代全部：

```go
maps.DeleteFunc(m, func(k string, v int) bool { return v <= 0 })
```

值得知道的是：在 `range` **期间**删除在 Go 中*早就*是安全的——
尚未到达的条目只是不会被产出。两步做法很大程度上只是民间说法。
无论如何 `DeleteFunc` 更清晰，并且一行就说出了意图。

## 3. 迭代器：`Keys`、`Values`、`All`

自 Go 1.23 起这些返回的是**迭代器**，而不是切片：

```go
for k := range maps.Keys(m) { … }                // iter.Seq[K]
for k, v := range maps.All(m) { … }              // iter.Seq2[K, V]

keys := slices.Collect(maps.Keys(m))             // 如果你想要切片
sorted := slices.Sorted(maps.Keys(m))            // 一次调用得到排序结果
```

最后一行回答了映射遍历随机化的问题：`slices.Sorted(maps.Keys(m))`
是产生稳定输出的惯用方式。（直接返回切片的
`golang.org/x/exp/maps.Keys` 是更老的 API——不要把两者混淆。）

## 4. 包的其余部分

| 调用 | 作用 |
|---|---|
| `maps.Clone(m)` | 浅的独立拷贝 |
| `maps.Equal(a, b)` | 相同的键和 `==` 相等的值 |
| `maps.EqualFunc(a, b, eq)` | 相同，但使用自定义比较 |
| `maps.Copy(dst, src)` | 将 `src` 合并进 `dst`，覆盖已有键 |
| `maps.DeleteFunc(m, del)` | 删除匹配的条目 |
| `maps.Keys` / `Values` / `All` / `Insert` / `Collect` | 迭代器桥接 |

`maps.Equal` 值得特别指出：映射**不能**用 `==` 比较（只能与 `nil` 比较），
所以在这个包之前，每个比较两个映射的测试都用 `reflect.DeepEqual`。
`maps.Equal` 类型安全、更快，而且名副其实。

## 常见陷阱

- **`cp := m` 共享同一个映射。** 只有 `maps.Clone` 会复制它。
- **`Clone` 是浅拷贝** —— 嵌套的切片、映射和指针仍然共享。
- **`Clone(nil)` 返回 `nil`**，可读但写入会 panic。
- **`maps.Keys` 返回迭代器，不是切片**（1.23+）。用
  `slices.Collect` 或 `slices.Sorted` 包装。
- **`maps.Copy(dst, src)` 会覆盖** `dst` 中已有的键。
- **这些都不是并发安全的。** 与写入发生竞态的 `Clone` 仍是数据
  竞争——见 `safety2`。

## 练习列表

- **mapspkg1** — 用 `maps.Clone` 替换 `cp := settings`，让调用者的映射
  不受影响。
- **mapspkg2** — 把先收集再删除的循环合并为 `maps.DeleteFunc`。

## 来源参考

- [pkg.go.dev：maps](https://pkg.go.dev/maps) ·
  [slices](https://pkg.go.dev/slices)
- [Go 1.21 发布说明：maps](https://go.dev/doc/go1.21#maps) ·
  [Go 1.23：迭代器](https://go.dev/doc/go1.23#iterators)
- [Go 博客：Go maps in action](https://go.dev/blog/maps)

**下一章：[structured_logging](../structured_logging/) →** — 现代服务在
第一行就会用到的另一个包。
