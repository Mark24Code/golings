# 切片

切片是 Go 中的主力集合类型，它是三个字的数据：指向数组的
**指针**、一个**长度**和一个**容量**。整个类型就是如此。关于切片的
一切令人意外之处 —— 为什么 `append` 有时影响第二个切片、有时不影响，
为什么把它传给函数能让它修改你的数据却不能扩展它 —— 都直接源自
这三个字段。

这里的四个练习从底层构建这个图景：创建一个切片、取子切片、向它
追加元素，以及越界索引它。

## 1. 切片头

```go
s := make([]int, 3, 5)   // 长度 3，容量 5
```

```ascii
s -> ptr ──► [ 0 ][ 0 ][ 0 ][ _ ][ _ ]   底层数组，长 5
     len = 3   \______ 可见 ______/
     cap = 5   \___________ 通过重新切片可达 ___________/
```

```mermaid
flowchart LR
  H["切片头<br/>ptr · len=3 · cap=5"] --> A["底层数组<br/>0 0 0 _ _"]
  H --> L["len：可以索引的范围"]
  H --> C["cap：append 在重新分配前可用的空间"]
```

- **`len(s)`** —— 你现在可以索引的元素个数。`s[3]` 会 panic。
- **`cap(s)`** —— 从 `s` 的起始位置算起，底层数组能容纳的元素个数。
  `append` 可以不分配就直接使用这些空闲空间。

`make([]T, len, cap)` 需要元素类型；`slices1` 把它漏掉了。字面量
（`[]int{1,2,3}`）会分配数组并设置 `len == cap`。切片的零值是 `nil`：
`len` 为 0，`cap` 为 0，没有数组 —— 并且完全可以正常使用，因为
`append` 和 `range` 都能处理它。

## 2. 子切片：`s[low:high]`

```go
names := [4]string{"John", "Maria", "Carl", "Peter"}
last := names[2:4]   // ["Carl" "Peter"] —— 包含 2，不包含 4
all  := names[:]     // 整个数组，作为切片
```

`low` 是包含的，`high` 是排除的，所以长度是 `high-low` —— 这就是
`slices2`。上界可以到 `cap`，而不仅仅是 `len`，这就是为什么
`s[2:4]` 在长度为 3 的切片上也可能合法。

结果**共享同一个底层数组**。写 `last[0] = "X"` 会改变
`names[2]`。没有任何复制，这既让子切片零成本，也让它成为
意外的来源。当子切片必须独立时，使用 `slices.Clone(s)`。

这种共享也有内存方面的后果：一个百万元素数组的 10 元素子切片会让
整个数组保持存活，因为指针仍指向它内部。

## 3. `append` 与重新分配步骤

```go
s = append(s, "Peter")        // 始终要赋值结果
```

如果有多余容量，`append` 会直接写入。如果没有，它会
**分配一个更大的数组，复制所有内容，并返回指向新数组的头** ——
这就是为什么返回值不可忽略。`slices3` 就是那一行。

```ascii
还有剩余容量：                 没有剩余容量：
  之前    [a][b][ _ ]            之前    [a][b][c]      <- len == cap
  append  [a][b][c]              append  分配 [a][b][c][d][_][_][_][_]
  同一个底层数组                         复制，然后写入；新数组
```

由此得出两点：

- **别名效应是有条件的。** 增长之前，共享数组的切片能看到你的
  append；增长之后看不到，因为你已经搬走了。依赖任何一种行为的代码
  都很脆弱 —— 当你想共享或不想共享时，显式复制。
- **增长是摊还的，而非免费的。** 运行时大致将小切片容量翻倍，对大切片
  用较小的因子增长，所以 n 次 append 总计花费 O(n)。当你知道大小时，
  明确说出来：`make([]T, 0, n)` 避免所有中间复制。

## 4. 边界与 panic

```go
names := []string{"John", "Maria", "Carl", "Peter"}
names[3]      // "Peter" —— 有效
names[4]      // panic: index out of range [4] with length 4
names[5:10]   // panic: slice bounds out of range [:10] with capacity 4
```

`slices4` 包含这两个错误。索引检查依据 `len`；切片检查依据 `cap`。
编译器能证明有问题的常量索引会构建失败；任何计算得出的值会在运行时
panic。Go 中不存在静默的越界读取。

## 常见陷阱

- **始终使用 `append` 的返回值。** 单独写 `append(s, x)` 是丢弃结果，
  而且 `go vet` 会指出它。
- **函数内的 `s = append(s, x)` 不会扩展调用者的切片。**
  头是复制出来的；调用者仍看到旧的长度。应当返回该切片。
- **子切片共享存储**，直到某次 `append` 迫使重新分配。
- **`s[i:j]` 会让整个底层数组保持存活** —— 如果你只保留大缓冲区的
  一小段窗口，请克隆。
- **切片不可比较。** `s1 == s2` 无法编译（只有 `s == nil` 可以）；
  使用 `slices.Equal`。
- **`nil` 切片可用**：`len`、`range` 和 `append` 都能工作。作为空值，
  优先使用它而不是 `[]T{}`。

## 练习列表

- **slices1** —— `make` 需要元素类型：`make([]int, 3, 10)`，然后读取
  `len` 和 `cap`。
- **slices2** —— 用 `[low:high]` 边界取最后两个元素。
- **slices3** —— `append` 一个元素并返回新的切片。
- **slices4** —— 修复一个越界索引和一个越界子切片。

## 来源参考

- [Go 博客：Go Slices — 用法与内部实现](https://go.dev/blog/slices-intro) ——
  本章所基于的头部示意图
- [Go 博客：Arrays, slices (and strings): the mechanics of 'append'](https://go.dev/blog/slices)
- [Go 规范：切片类型](https://go.dev/ref/spec#Slice_types) ·
  [追加与复制](https://go.dev/ref/spec#Appending_and_copying_slices)
- [`src/runtime/slice.go`](https://github.com/golang/go/blob/master/src/runtime/slice.go)
  —— `growslice`，实际的增长策略
- [pkg.go.dev：slices](https://pkg.go.dev/slices) —— `Clone`、`Equal`、`Sort`、
  `Contains` 等

**下一篇：[loops](../loops/) →**，一次一个索引地遍历切片，以及
Go 唯一循环的其他形态。
