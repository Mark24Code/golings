# unsafe 包

`unsafe` 是 Go 逃离类型系统的逃生舱。它没有运行时表示，也不生成代码——它是
一条要求停止检查的编译期指令。借助它可以读取结构体的内存布局、把一种类型
重新解释为另一种类型，以及在不复制的情况下在 `[]byte` 和 `string` 之间
转换。

这个名字就是文档。使用 `unsafe` 的代码不受 Go 1 兼容性承诺的保护、对竞态
检测器的常规保证不可见，并且可能以 Go 其余部分无法做到的方式破坏内存。
这两个练习只涉及两个成熟且受规范认可的惯用法。

## 1. 布局内省：`Sizeof`、`Offsetof`、`Alignof`

```go
type Record struct {
    A byte
    B int64
    C int32
}

unsafe.Sizeof(Record{})     // 包含填充在内的总大小
unsafe.Offsetof(r.C)        // C 在 Record 中的字节偏移
unsafe.Alignof(r.B)         // B 的对齐要求
```

`unsafe1`。三者都是编译期求值的**常量表达式**——零运行时开销，而且与
`reflect` 不同，它们完全不需要值。它们用来回答“为什么这个结构体的字段
加起来只有 13 字节，整体却是 24 字节？”：

```ascii
type Record struct {        offset  bytes
    A byte                    0     [A][pad × 7]
    B int64                   8     [........ B ........]
    C int32                  16     [.. C ..][pad × 4]
}                                   = 24 bytes total

reordered (B, C, A):        offset
    B int64                   0     [........ B ........]
    C int32                   8     [.. C ..][A][pad × 3]
    A byte                   12
                                    = 16 bytes total
```

相同的字段，内存少了 33%，因为编译器**不会重排字段**。只有当你有数百万个
实例时这才重要——而这时，`unsafe.Sizeof` 加上 `go vet` 的 `fieldalignment`
检查就是发现它的方法。

## 2. 零拷贝 `[]byte` ⇄ `string`

```go
func bytesToString(b []byte) string {
    return unsafe.String(unsafe.SliceData(b), len(b))
}

func stringToBytes(s string) []byte {
    return unsafe.Slice(unsafe.StringData(s), len(s))
}
```

`unsafe2`。普通转换 `string(b)` 和 `[]byte(s)` 会**分配并复制**，因为字符串
不可变而切片可变——共享内存会让一方破坏另一方的契约。这些构造器通过把
切片的底层数组交给字符串来跳过复制。

义务转移到了你身上：**只要字符串还存在，这些字节就绝不能修改。** 否则你
会得到一个内容会变化的字符串，这破坏了运行时以及每个 map 实现都依赖的
不变量。

`unsafe.String`、`StringData`、`Slice` 和 `SliceData`（Go 1.17/1.20）取代了
旧的 `*reflect.StringHeader` 转换，后者从来都不是真正安全的——头部类型不
保证与运行时的布局一致。请使用这些构造器。

值得使用的场景：解码热路径中，来自缓冲区的 `[]byte` 被用作 map 键或用于
比较，并且之后可以证明这些字节是只读的。其他所有场景，`string(b)` 只有
一次分配，而且解释起来无限简单。

## 3. 仍然适用的规则

`unsafe.Pointer` 是通用指针类型，规范恰好列出了六种合法的转换模式。这里
重要的两种：

- **`*T1` → `unsafe.Pointer` → `*T2`** 在布局兼容时合法。
- **指针运算必须在单个表达式中完成**：
  `unsafe.Pointer(uintptr(p) + offset)`。先把 `uintptr` 存入变量的做法是
  bug，因为 `uintptr` *不是*引用——垃圾回收器可能在两条语句之间移动或
  释放对象。

在 `go vet`（它有 `unsafeptr` 检查）和 `go test -race` 下运行任何使用
`unsafe` 的代码，并考虑使用 `GOEXPERIMENT=cgocheck2` 做更深入的验证。

## 4. 何时不用

几乎总是。使用 `unsafe` 之前诚实的检查清单：

1. 你测量过吗，这真的是瓶颈吗？
2. 存在安全的 API 吗？（`strings.Builder`、`slices`、泛型、`binary`）
3. 它依赖的假设会被未来的 Go 版本打破吗？
4. 它是否被隔离在一个小型、有测试、有文档的函数后面？

标准库自身正是在这些条件下使用 `unsafe`——在 `strings`、`sync` 和
`reflect` 内部，包裹在你不知不觉使用的安全 API 里。这就是范式：受控、
有理有据，并且从不在整个代码库中扩散。

## 常见陷阱

- **`uintptr` 不是指针。** GC 不追踪它；存储的 `uintptr` 可能比它所指的
  对象活得更久。
- **修改零拷贝字符串背后的字节**会破坏字符串不可变性，既不报错也不崩溃
  ——直到有东西对它做哈希。
- **`unsafe.Sizeof` 在编译期求值，且不包含所引用的数据**——它是切片头
  的大小，而不是其元素的大小。
- **结构体布局不属于语言规范。** 未来的编译器可能以不同方式填充。
- **`unsafe` 会为该代码禁用兼容性承诺。**
- **旧的 `reflect.StringHeader`/`SliceHeader` 转换已弃用**——使用
  `unsafe.String`/`Slice`。

## 练习列表

- **unsafe1** — 用 `unsafe.Offsetof` 报告字段的字节偏移。
- **unsafe2** — 构建一个共享 `[]byte` 底层数组的字符串。

## 来源参考

- [Go spec: Package unsafe](https://go.dev/ref/spec#Package_unsafe) — 六种
  合法的 `unsafe.Pointer` 模式
- [pkg.go.dev: unsafe](https://pkg.go.dev/unsafe) — `String`、`StringData`、
  `Slice`、`SliceData`
- [Go 1.20 release notes](https://go.dev/doc/go1.20#unsafe) ·
  [`go vet` unsafeptr](https://pkg.go.dev/cmd/vet)

**下一篇：[files](../files/) →** — 回到安全地带，以及 `io` 接口为之而生的
日常 I/O。
