## arrays1 — 索引从零开始

```go
func first(colors [3]string) string { return colors[0] }
func last(colors [3]string) string  { return colors[2] }
```

**为什么可行**

- `[3]string` 的有效索引是 0、1 和 2。第一个元素是 `[0]`，
  最后一个是 `len-1`，即 `[2]`——不是 `[3]`。

**常见错误**

- 把 `colors[3]` 当作“第三个”。Go 在**编译期**捕获常量索引
  （`invalid argument: index 3 out of bounds [0:3]`）；计算出的
  索引越界则会在运行时 panic。无论哪种方式，都不会静默读取
  越界之后的内容。

**关键细节：** 长度是类型的一部分——`[3]string` 和 `[4]string` 是
不同类型，所以这里 `len(colors)` 是编译期常量。应当接受任意数量
字符串的函数使用切片 `[]string`。

**另见：** arrays2（一种元素类型）· slices2（`[low:high]` 边界）·
slices4（那些 panic）· [章节](../README.md)

**参考资料**

- Go 语言规范 — 数组类型：https://go.dev/ref/spec#Array_types
- Go 语言之旅 — 数组：https://go.dev/tour/moretypes/6
