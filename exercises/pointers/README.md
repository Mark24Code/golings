# 指针

Go 中**一切**都按值传递。函数会收到每个参数的副本，所以给参数赋值
不会对调用者产生任何可见的变化。指针就是让你改变这一行为的方式：
你传入的不是值本身，而是它的地址，函数通过该地址写入调用者自己的内存。

这就是指针的全部用途，而这三个练习也正是完整的故事——
通过 `*int` 写入、通过 `*Account` 修改结构体，并并排看到值参数做不到
而指针参数可以做到的事情。

## 1. `&` 与 `*`

```go
n := 21
p := &n        // p 是一个保存 n 地址的 *int
*p = *p * 2    // 通过指针写入
fmt.Println(n) // 42 — 调用者的变量已经改变
```

- `&x` 获取 `x` 的地址，得到一个 `*T`。
- `*p` 是**解引用**：作为值时它读取 `p` 指向的内容，在 `=` 左边时它向那里写入。
- 类型位置的 `*T` 表示“指向 T 的指针”；同一个符号，两种用途。

指针的零值是 `nil`，解引用 `nil` 会触发 panic：
`invalid memory address or nil pointer dereference`。Go 中没有指针运算：
你不能执行 `p + 1`，这消除了一整类内存 bug（而这正是 `unsafe.Pointer`
存在的目的——有意且显式地允许它）。

## 2. 为什么值参数无法修改

```go
func incValue(c Counter)  { c.N++ }   // 修改的是副本
func incPointer(c *Counter) { c.N++ } // 修改的是调用者的 Counter
```

```ascii
incValue(c)                      incPointer(&c)

  调用者   c: [ N=0 ]              调用者   c: [ N=0 ] ◄──┐
                │ 拷贝                                     │ 写入这里
  被调用者 c: [ N=0 ] -> N=1       被调用者 c: ptr ───────┘
           （返回时丢弃）
```

```mermaid
flowchart LR
  subgraph V["值参数"]
    C1["调用者: N=0"] -- 拷贝 --> P1["参数: N=0 → 1"]
    P1 -.丢弃.-> C1
  end
  subgraph P["指针参数"]
    C2["调用者: N=0 → 1"] -- 地址 --> P2["参数: *Counter"]
    P2 -- 通过指针写入 --> C2
  end
```

`pointers3` 同时运行两者并断言两者结果：值版本*必须不*改变调用者，
指针版本*必须*改变调用者。

切片、映射和通道看起来像例外——函数无需指针就能修改它们的内容——
但并不是。被复制的是一个指向共享数据的小头部，所以头部是副本，而数据是共享的。
这就是为什么在函数内部调用 `append` 不会扩展调用者的切片：它改变的是副本的长度。

## 3. 结构体与自动解引用

```go
func deposit(a *Account, amount int) {
    a.Balance += amount    // 不需要写成 (*a).Balance
}
```

Go 在通过指针访问字段和调用方法时会自动解引用，所以无论 `a` 是 `Account`
还是 `*Account`，`a.Balance` 都能用。显式写成 `(*a).Balance` 是合法的，但
永远不会有人这么写。

反过来也会发生：在可寻址的值上调用指针接收者方法时，Go 会自动为
你取地址（`r.Scale(2)` 变成 `(&r).Scale(2)`）。这是 `methods` 章节的主题，
也是为什么接收者的选择比第一眼看上去更重要。

## 4. 值实际存放在哪里

```go
func newCounter() *Counter {
    c := Counter{}   // 看起来像局部变量
    return &c        // ……然而返回它的地址是安全的
}
```

在 C 中这是悬空指针。在 Go 中这很平常：编译器会进行**逃逸分析**，
任何地址生命周期超过函数的值都会分配在堆上而不是栈上，只要还有东西引用它，
垃圾回收器就会让它保持存活。

所以“栈还是堆”不是由你声明的——而是推断出来的。你可以看到这个决定：

```sh
go build -gcflags='-m' ./...    # "moved to heap: c", "does not escape"
```

不逃逸的值留在栈上，回收几乎不花成本。这就是为什么取指针并不自动意味着优化：
它可能把一个原本可以零成本的值推到堆上。

## 常见陷阱

- **解引用 `nil` 会触发 panic。** 要检查那些确实可能不存在的指针。
- **在 `nil` 接收者上使用指针接收者是可以的**——*直到*它访问某个字段为止：
  方法可以在 `nil` 指针上调用。
- **指向循环变量的指针在 Go 1.22 之前是个陷阱**，那时每次迭代共享同一个
  变量。从 1.22 起，每次迭代都有自己独立的变量。
- **左边的 `*p` 写入；右边的 `*p` 读取。** 相同的语法，却是学习时最常见的
  困惑来源。
- **不要为了“避免复制”而反射性地取指针**——对于小结构体，复制比堆分配和
  间接访问更便宜。
- **映射不允许 `&m[k]`**（元素会移动）；切片的 `&s[i]` 可以，直到一次
  `append` 重新分配。

## 练习列表

- **pointers1**——通过 `*int` 写入，使调用者的 `int` 翻倍。
- **pointers2**——通过 `*Account` 给 `Account` 的余额增加金额。
- **pointers3**——证明差异：值参数必须不改变调用者，指针参数必须改变调用者。

## 参考资料

- [Go spec: Pointer types](https://go.dev/ref/spec#Pointer_types) ·
  [Address operators](https://go.dev/ref/spec#Address_operators)
- [Go FAQ: When are function parameters passed by value?](https://go.dev/doc/faq#pass_by_value)
- [Go FAQ: stack or heap?](https://go.dev/doc/faq#stack_or_heap) — 语言作者
  亲口讲述的逃逸分析
- [Effective Go: Pointers vs. Values](https://go.dev/doc/effective_go#pointers_vs_values)
- [A Tour of Go: Pointers](https://go.dev/tour/moretypes/1)

**下一章：[methods](../methods/) →**——同样的值/指针选择，在接收者上做一次，
并在该类型被使用的所有地方生效。
