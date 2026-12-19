# 标准库要点

Go 的标准库是大量生产级 Go 项目只有短短几行 `go.mod` 的原因。JSON、HTTP、
时间、正则表达式和文件 I/O 都随工具链一起发布，受兼容性承诺保护，而且通常
足够好——想引入依赖总得有个理由。

这七个练习带你巡览几乎每个程序都会用到的包：`encoding/json`、`io`、
`slices`、`time`、`strconv`、`regexp`，以及一个值得了解的较新的 JSON 特性。

## 1. `encoding/json`：标签就是模式

```go
type User struct {
    Name string `json:"full_name"`
    Age  int    `json:"user_age"`
}

json.Unmarshal(data, &u)     // 注意这里是指针
out, err := json.Marshal(u)
```

封送（Marshal）会通过反射遍历结构体，因此立刻可以推出两条规则：

- **只有导出字段是可见的。** 小写字段对 `encoding/json` 不可见——不报错、
  没有键，只是数据缺失。这是 Go 中最常见的 JSON 错误。
- **标签负责重命名**，没有标签时则原样使用字段名。解码时的匹配不区分
  大小写，所以 `Name` 本来就能接受 `"name"`——`stdlib1` 需要标签，是因为
  它的键差异不止大小写。

有用的标签选项：`json:"-"`（从不编码）、`json:"name,omitempty"`（为空时
省略），以及 `json:",string"`（把数字编码成 JSON 字符串）。

解码到 `any` 会得到 `map[string]any`，其中每个数字都是 `float64`——用来
探索可以，写正式代码就很痛苦。请解码到结构体。

## 2. `io.Reader` / `io.Writer`：一切都能对话的两个接口

```go
type Reader interface { Read(p []byte) (n int, err error) }
type Writer interface { Write(p []byte) (n int, err error) }

n, err := io.Copy(dst, src)     // 从任意 Reader 流式复制到任意 Writer
```

各自只有一个方法，合起来却能覆盖文件、网络连接、缓冲区、压缩器、哈希器和
HTTP 响应体。`stdlib2` 就是 `io.Copy`——不用把整个输入读进内存就能流式
复制的调用。

值得记住的术语表：

| 调用 | 作用 |
|---|---|
| `io.Copy(dst, src)` | 流式复制全部内容，使用固定大小的缓冲区 |
| `io.ReadAll(r)` | 读入内存（仅在确认内容很小时使用） |
| `strings.NewReader(s)` / `bytes.NewReader(b)` | 把数据变成 Reader |
| `io.LimitReader(r, n)` | 限制可读取的量——处理不可信输入时使用 |
| `io.TeeReader(r, w)` | 边读边复制 |
| `io.MultiWriter(a, b)` | 同时写入多个目标 |

`Read` 返回 `io.EOF` 不是失败，而是流的结束方式。

## 3. `slices` 与泛型辅助函数

```go
out := slices.Clone(nums)
slices.Sort(out)                                   // 升序
slices.SortFunc(out, func(a, b int) int { return b - a })   // 自定义顺序
slices.Reverse(out)
slices.Contains(out, 3)
i, found := slices.BinarySearch(out, 3)
```

`stdlib3` 要求降序排序，有两种惯用解法：先排序再 `slices.Reverse`，或者用
`slices.SortFunc` 传入返回负数、零或正数的比较函数——契约与 `cmp.Compare`
相同（而与旧的 `sort.Slice` 的约定相反，后者接收 `less bool`）。

`slices.Sort` 不是稳定排序；`slices.SortStableFunc` 是。另外 `slices.Clone`
比看起来更重要——关于 map 的同样陷阱请参见 `maps_package` 章节。

## 4. `time`：参考时间布局

Go 用**示例**而不是 `%Y-%m-%d` 这样的代码来格式化日期：

```
Mon Jan  2 15:04:05 MST 2006
 |    |   |  |  |  |   |  |
 |    |   |  |  |  |   |  +-- 2006  年
 |    |   |  |  |  |   +----- MST   时区
 |    |   |  |  |  +--------- 05    秒
 |    |   |  |  +------------ 04    分
 |    |   |  +--------------- 15    时（24 小时制；12 小时制用 03）
 |    |   +------------------ 2     日
 |    +---------------------- Jan   月
 +---------------------------- Mon  星期
```

这个参考时刻是 `01/02 03:04:05PM '06 -0700`——数字 1 到 7 依次出现，这就是
记忆口诀。因此 `"2006-01-02"` 表示 YYYY-MM-DD（`stdlib4`），而 `"15:04:05"`
是 24 小时制时间。

另外值得知道：`time.Duration` 是以纳秒为单位的具名 `int64`，所以
`5*time.Second` 是算术运算而不是构造函数；比较时间请用 `Before`、`After`、
`Equal`——绝不要用 `==`，它还会比较单调时钟读数和时区位置。

## 5. `strconv`：字符串 ↔ 数字

```go
n, err := strconv.Atoi("21")            // 字符串 -> 整数
s := strconv.Itoa(21)                   // 整数 -> 字符串
f, err := strconv.ParseFloat("3.14", 64)
b, err := strconv.ParseBool("true")
q := strconv.Quote(s)                   // "with \"escapes\""
```

`stdlib5`。错误才是重点：`Atoi("nope")` 返回 `*strconv.NumError`，借此你
可以区分“用户输入了乱码”和“用户输入了 0”。

**不要**为此使用 `fmt.Sprintf("%d", n)`——`strconv.Itoa` 快好几倍，而且
意图明确。另外 `string(65)` 不是类型转换，而是 rune `"A"`；`go vet` 会
对此报警。

## 6. `regexp`：只编译一次

```go
var emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func isEmail(s string) bool { return emailRe.MatchString(s) }
```

`stdlib6`。编译是昂贵的部分，所以在包级别用 `MustCompile` 编译（模式有
错误时会 panic——在初始化时这是正确的，因为一个无法编译的字面量模式是
你应该立刻得知的 bug），在热路径中只调用 `MatchString`。

Go 的 `regexp` 使用 RE2：**线性时间，无回溯**，因此免疫于灾难性回溯造成的
拒绝服务。代价是不支持反向引用，也不支持前瞻。注意 `MatchString` 会在
字符串的任意位置搜索，除非你用 `^…$` 锚定。

对于固定子串，`strings.Contains`/`HasPrefix` 比正则表达式快得多。

## 7. `omitzero` 与 `omitempty`（Go 1.24）

```go
type Event struct {
    Name string    `json:"name"`
    At   time.Time `json:"at,omitzero"`   // 以前是 omitempty
}
```

`omitempty` 比 Go 类型系统的大部分历史都古老。它会省略空字符串、零值数字、
`false` 以及 nil/空的集合——但**结构体对它来说永远不是“空”的**，所以零值
`time.Time` 会被封送成 `"0001-01-01T00:00:00Z"`。`stdlib7` 就是这样一个
令人意外的问题。

`omitzero`（Go 1.24）会询问类型本身是否为零值（存在 `IsZero() bool` 时
使用它），因此零值 `time.Time` 会按预期消失。结构体以及任何有明确零值的
类型请用 `omitzero`；而“省略空切片”仍用 `omitempty` 更合适。

## 常见陷阱

- **未导出字段对 `encoding/json` 不可见。**
- **`json.Unmarshal` 需要指针**——传值会在运行时失败，而不是编译时。
- **对不可信响应体使用 `io.ReadAll` 是内存炸弹。** 用
  `io.LimitReader` 包裹它，或使用 `http.MaxBytesReader`。
- **`io.EOF` 是正常结束**，不是要上报的错误。
- **时间布局是参考日期**，不是格式字符串——
  `"YYYY-MM-DD"` 会静默产生垃圾输出而不是报错。
- **绝不要用 `==` 比较 `time.Time`**；请用 `Equal`。
- **在函数内部调用 `regexp.MustCompile`** 会在每次调用时重新编译。
- **`omitempty` 无法省略零值结构体**——那正是 `omitzero` 的用途。

## 练习列表

- **stdlib1** — 给结构体加标签，让 JSON 键映射到字段上。
- **stdlib2** — 用 `io.Copy` 把 Reader 流式写入缓冲区。
- **stdlib3** — 用 `slices` 辅助函数降序排序。
- **stdlib4** — 用参考布局解析日期。
- **stdlib5** — 把字符串转换为数字并处理失败。
- **stdlib6** — 只编译一次模式并用它匹配。
- **stdlib7** — 把 `omitempty` 换成 `omitzero`，让零值时间消失。

## 来源参考

- [pkg.go.dev: encoding/json](https://pkg.go.dev/encoding/json) ·
  [io](https://pkg.go.dev/io) · [slices](https://pkg.go.dev/slices) ·
  [time](https://pkg.go.dev/time) · [strconv](https://pkg.go.dev/strconv) ·
  [regexp](https://pkg.go.dev/regexp)
- [Go blog: JSON and Go](https://go.dev/blog/json)
- [Go blog: Regular Expression Matching Can Be Simple And Fast](https://swtch.com/~rsc/regexp/regexp1.html)
  — 为什么 RE2 没有回溯
- [Go 1.24 release notes: omitzero](https://go.dev/doc/go1.24#encoding-json)

**下一篇：[maps_package](../maps_package/) →** — 同样的泛型辅助函数，
用于 map，以及那个并非拷贝的拷贝。
