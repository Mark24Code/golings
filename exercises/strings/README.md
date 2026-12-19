# 字符串

Go 字符串是**不可变的字节序列**。不是字符——是字节。它习惯上使用 UTF-8
编码，Go 中关于字符串的所有令人困惑之处都源于这两个事实：`len("héllo")`
是 6，`s[0]` 给你一个数字，而且你完全不能给 `s[0]` 赋值。

一旦字节/字符的区别清楚了，剩下的就是一个小标准库：`strings` 用于整串操作，
`unicode/utf8` 用于计数和解码，当你确实需要按字符索引时用 `[]rune`，
在循环中拼接字符串时用 `strings.Builder`。

## 1. 字符串值实际上是什么

字符串头是两个机器字：一个指向字节的指针，和一个长度。没有容量，没有终止符。

```ascii
s := "héllo"

header:   ptr ──► [ 'h' ][ 0xC3 ][ 0xA9 ][ 'l' ][ 'l' ][ 'o' ]
          len = 6          \_____ é _____/

len(s)                       -> 6   字节
utf8.RuneCountInString(s)    -> 5   字符
s[1]                         -> 195 é 的一个字节，而不是 "é"
```

```mermaid
flowchart LR
  H["string header<br/>ptr + len=6"] --> B["bytes: h | C3 A9 | l | l | o"]
  B --> R1["len(s) = 6 字节"]
  B --> R2["RuneCountInString = 5 个 rune"]
```

因为头部带着长度，子字符串很廉价：`s[1:3]` 不做任何分配，它只是创建一个
指向相同字节的新头部。而因为字符串不可变，共享这些字节总是安全的——
这正是它们不可变的原因。

不可变性也意味着 `s[0] = 'H'` 无法编译。请构建一个新字符串，
或者在 `[]byte` 上操作再转换。

## 2. 字节、rune 与三种索引形式

一个 **rune** 是一个 Unicode 码点（`int32`）。UTF-8 用 1–4 个字节存储一个：
ASCII 占 1 个，大多数欧洲重音字符占 2 个，CJK 占 3 个，emoji 占 4 个。

```go
s := "héllo"

s[1]                          // 字节 195 — é 的一半
for i, r := range s { … }     // r 是 rune；i 是它的字节偏移
[]rune(s)[1]                  // 'é' — 但这会分配一个新的 []rune
utf8.RuneCountInString(s)     // 5，不分配
```

在字符串上 `for … range` 会边走边解码 UTF-8：对于 `"héllo"`，索引会跳 0, 1, 3,
4, 5，因为 `é` 占两个字节。用 `s[i]` 索引不做任何解码——它只交还一个字节。

只有当你需要按字符随机访问（反转、取“第三个字符”）时才转换成 `[]rune`。
它会复制整个字符串，所以时间和内存都是 O(n)——这就是
`RuneCountInString` 作为独立函数存在的原因。

`strings2` 正是这一点：`len(s)` 对 `"hello"` 通过，对
`"héllo"` 和 `"世界"` 失败。

## 3. `strings` 包

日常操作，全部返回**新**字符串：

| 需求 | 调用 |
|---|---|
| 大小写 | `ToLower`、`ToUpper`、`EqualFold`（不区分大小写比较） |
| 搜索 | `Contains`、`HasPrefix`、`HasSuffix`、`Index` |
| 编辑 | `ReplaceAll`、`Trim`、`TrimSpace`、`TrimPrefix` |
| 分割/连接 | `Split`、`SplitN`、`Fields`、`Join` |
| 构建 | `Repeat`、`strings.Builder` |

`strings1` 组合其中两个——`ToLower` 然后 `ReplaceAll`——来生成一个 slug。

两个值得尽早养成的习惯：

- **不区分大小写比较用 `EqualFold`**，而不是 `ToLower(a) == ToLower(b)`
  ——它避免两次分配，并且正确处理 Unicode 折叠。
- **循环中拼接用 `strings.Builder`。** `s += x` 每次迭代都会分配一个新
  字符串，所以对 n 个元素循环会复制 O(n²) 字节；`Builder`
  只增长一个缓冲区：

```go
var b strings.Builder
for _, w := range words {
    b.WriteString(w)
}
return b.String()
```

## 4. 转换及其开销

```go
b := []byte(s)     // 复制
s2 := string(b)    // 复制回来
r := []rune(s)     // 解码并复制
```

每次转换都会分配，因为字符串不能与切片共享可变内存。编译器会优化少数常见情况
（`for i, c := range []byte(s)`、以 `string(b)` 为键的 map 查找），
但除此之外请假定会发生复制。

`string(65)` 是一个编译器现在会以 vet 错误拒绝的陷阱：它产生
`"A"`（该数值对应的 rune），而不是 `"65"`。你真正想用的是
`strconv.Itoa(65)`。

## 常见陷阱

- **`len(s)` 是字节数。** “这段文本有多长？”的唯一正确答案取决于你指的是
  字节、rune 还是用户可见的字形——而带修饰符的 emoji 每个就有好几个 rune。
- **字符串不可变**：永远不能 `s[0] = 'H'`。
- **`s[i]` 是 `byte`**，在错误偏移处切片（对 `"世界"` 取 `s[0:2]`）
  会产生无效 UTF-8，打印为 `�`。
- **子字符串共享内存。** 持有一个 10 MB 字符串的 10 字节子串会让这 10 MB
  全部存活；如果它比原串活得更久，请复制（`strings.Clone`）。
- **循环中的 `+=` 是二次方的。** 使用 `strings.Builder`。
- **`strings.Split(s, "")` 按 UTF-8 序列切分**，而不是按字节——这是该包
  少数几个认得 rune 的地方之一。

## 练习列表

- **strings1** — 用 `strings` 包转小写并替换，构建 slug。
- **strings2** — 用 `unicode/utf8` 统计字符而不是字节。

## 来源参考

- [Go 博客：字符串、字节、rune 和字符](https://go.dev/blog/strings) —
  权威解释，值得完整阅读
- [Go 语言规范：字符串类型](https://go.dev/ref/spec#String_types) ·
  [带 range 子句的 for 语句](https://go.dev/ref/spec#For_range)
- [pkg.go.dev：strings](https://pkg.go.dev/strings) ·
  [strings.Builder](https://pkg.go.dev/strings#Builder) ·
  [unicode/utf8](https://pkg.go.dev/unicode/utf8)
- [Go 博客：文本规范化](https://go.dev/blog/normalization) — 当“相同的
  文本”不是相同的字节时

**基础层级的结尾。** 接下来：
[arrays](../arrays/) 和 [slices](../slices/)——同样的
指针加长度思想，只是变得可变且可增长。
