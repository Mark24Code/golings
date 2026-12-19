# 迭代器（iter.Seq）

在 Go 1.23 之前，惰性地生成一个序列意味着三种不令人满意的选择之一：事先构建整个
切片、交出一个通道（一个 goroutine、一次关闭，以及消费者提前离开时的泄漏），或者
在每个包中发明一个 `Next()`/`Err()` 接口。

基于函数的 range 取代了这一切。迭代器只是一个**特定形状的函数**，而 `for range`
知道如何驱动它：

```go
type Seq[V any]     func(yield func(V) bool)
type Seq2[K, V any] func(yield func(K, V) bool)
```

没有 goroutine，没有通道，每个元素没有分配，而且 `break` 可以正常工作。

## 1. 协议

```go
func countUp(n int) iter.Seq[int] {
    return func(yield func(int) bool) {
        for i := 1; i <= n; i++ {
            if !yield(i) {
                return          // 消费者停止了——停止生产
            }
        }
    }
}

for v := range countUp(3) { … }   // 1, 2, 3
```

编译器把 `range` 重写为一次调用：你的循环体**变成**了 `yield` 函数。所以控制权在
两者之间来回跳转：

```ascii
for v := range seq { body }

  seq(yield)                 yield = 循环体
    │
    ├─ yield(1) ──► body ──► true    （继续）
    ├─ yield(2) ──► body ──► true
    └─ yield(3) ──► body ──► false   （循环体中的 break/return）
                                └──► 迭代器必须立即返回
```

```mermaid
sequenceDiagram
  participant L as for-range 循环
  participant S as 迭代器函数
  L->>S: 调用 seq(yield)
  S->>L: yield(v1)
  L-->>S: true（继续）
  S->>L: yield(v2)
  L-->>S: false（break）
  S->>S: return — 停止生产
```

**`yield` 的返回值就是契约。** `false` 表示消费者已经离开；忽略它并继续 yield 的
迭代器会 panic（`runtime error: range function continued iteration after loop body exit`）
——或者更糟，继续做没人想要的工作。每次 `yield` 调用都要配上
`if !yield(v) { return }`。

## 2. `Seq2`，以及把成对顺序搞对

`iter.Seq2[K, V]` 产出两个值——映射中的键/值、切片中的索引/元素、扫描器中的
值/错误：

```go
func Enumerate(s []int) iter.Seq2[int, int] {
    return func(yield func(int, int) bool) {
        for i, v := range s {
            if !yield(i, v) {   // 索引在前，值在后
                return
            }
        }
    }
}
```

`iter2` 把它们交换了，这在编译上完全没问题——`Seq2[int, int]` 无法区分索引和值
——但在调用点会产生无意义的结果。当两部分类型相同时，测试就是你和静默 bug 之间的
唯一屏障。

## 3. 组合：过滤器、适配器和 `slices`

一个*接收*迭代器的迭代器，才是它开始产生价值的地方：

```go
func Filter[V any](seq iter.Seq[V], keep func(V) bool) iter.Seq[V] {
    return func(yield func(V) bool) {
        for v := range seq {
            if keep(v) && !yield(v) {
                return
            }
        }
    }
}
```

`iter1`。什么都不会被物化——`Filter` 是惰性的，只有消费者实际请求的值才会被计算。

标准库提供了流水线的两端：

| 调用 | 方向 |
|---|---|
| `slices.Values(s)`, `slices.All(s)` | 切片 → `Seq` / `Seq2` |
| `maps.Keys(m)`, `maps.Values(m)`, `maps.All(m)` | 映射 → `Seq` / `Seq2` |
| `slices.Collect(seq)`, `slices.Sorted(seq)` | `Seq` → 切片 |
| `maps.Collect(seq2)` | `Seq2` → 映射 |

注意 `iter3` 所基于的不对称性：`slices.Collect` 接收 `Seq`，而不是 `Seq2`。要收集
成对迭代器的值，你首先要把它**投影**下来——遍历这些对，只 yield 你想要的那一半。
这个适配器只有三行，而且经常出现。

## 4. `iter.Pull`：当 `range` 是错误形状时

`range` 循环从头到尾驱动一个迭代器。你无法暂停一个、推进另一个再恢复——而这正是
zip、合并或前瞻所需要的。`iter.Pull` 把迭代器反转成一对由你自己调用的函数：

```go
next, stop := iter.Pull(b)
defer stop()                    // 始终如此——它释放拉取机制

for x := range a {
    y, ok := next()             // 按需从 b 取一个值
    if !ok {
        break                   // b 已耗尽
    }
    out = append(out, x+y)
}
```

这就是 `iter4`。有问题的版本在遍历 `a` 的循环内部遍历 `b`，这会在每一轮都从
`b` 的开头重新开始——所以每一对都使用 `b` 的第一个元素，而且没人注意到 `b` 已经
耗尽。

`iter.Pull2` 对 `Seq2` 做同样的事。两者底层都用协程实现，所以 `stop()` 不是可选的
：跳过它会在垃圾回收前泄漏那个暂停的生产者。`next` 返回 `(V, bool)`，其中 `false`
表示序列已结束；在 `stop` 之后调用 `next` 会永远返回 `false`。

## 常见陷阱

- **忽略 `yield` 返回的 `false`** 会 panic 并报 "range function continued
  iteration after loop body exit"。
- **当两种类型匹配时，`Seq2` 的成对顺序不会被检查**。要测试它。
- **`slices.Collect` 接收 `Seq`，不是 `Seq2`** — 先投影。
- **迭代器是惰性的，通常可重复运行**；`slices.Values(s)` 可以 range 两次，但
  基于网络流的迭代器通常不行。说明你的迭代器属于哪种。
- **每次 `iter.Pull` 之后都要 `defer stop()`。**
- **`Seq` 不是快照。** 在迭代期间修改底层集合，与在普通 `range` 期间修改它有
  相同的风险。
- **错误需要 `Seq2[V, error]`** 或单独的 `Err()` — 协议本身没有错误通道。

## 练习列表

- **iter1** — 在 `iter.Seq[V]` 上构建一个惰性的 `Filter`。
- **iter2** — 从 `iter.Seq2` 中按正确顺序 yield `(index, value)`。
- **iter3** — 把 `Seq2` 投影为 `Seq`，让 `slices.Collect` 能接受它。
- **iter4** — 用 `iter.Pull` 驱动第二个序列，以锁步方式 zip 两个迭代器。

## 来源参考

- [Go 博客：基于函数类型的 range](https://go.dev/blog/range-functions) — 设计
  说明，包括为什么 `yield` 返回布尔值
- [pkg.go.dev：iter](https://pkg.go.dev/iter) — `Seq`、`Seq2`、`Pull`、`Pull2`
- [Go 规范：带 range 子句的 for 语句](https://go.dev/ref/spec#For_range)
  — 重写规则
- [pkg.go.dev：slices.Collect](https://pkg.go.dev/slices#Collect) ·
  [maps.All](https://pkg.go.dev/maps#All)

**下一章：[modules](../modules/) →** — 包如何命名、查找和版本化：这个仓库一直
在使用的 `go.mod`。
