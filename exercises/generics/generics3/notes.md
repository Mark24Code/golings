## generics3 — 泛型数据结构

```go
type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(x T) { s.items = append(s.items, x) }

func (s *Stack[T]) Pop() (T, bool) {
    if len(s.items) == 0 {
        var zero T
        return zero, false
    }
    top := s.items[len(s.items)-1]
    s.items = s.items[:len(s.items)-1]
    return top, true
}
```

**为什么可行**

- `Stack[T any]` 是泛型类型：一个定义即可服务于 `Stack[int]`、
  `Stack[string]` 以及任何类型。方法以 `*Stack[T]` 重复接收者的类型参数，
  并用 `T` 表示元素类型。

**底层原理**

- `var zero T` 是为未知类型生成“空值”的唯一方式 —— 你不能为可能是任意类型的
  `T` 写 `nil` 或 `0`。返回 `(T, bool)` 是你在映射上已经用过的逗号 ok
  惯用法的泛型写法。

**常见错误**

- 试图给方法自己的类型参数 ——
  `func (s *Stack[T]) Map[U any](...)`。方法只能使用**类型自身**的参数；
  其他任何东西都必须写成以栈为参数的普通函数。

**关键细节：**`Push` 和 `Pop` 需要指针接收者，因为两者都修改 `items`；
值接收者只会向副本追加。与其他类型相同的规则 —— 泛型不会改变方法集。

**另见：**generics4（函数参数）· methods1（接收者）·
slices3（`append` 语义）· maps3（逗号 ok）· [本章](../README.md)

**参考资料**

- Go 博客 — 泛型简介：https://go.dev/blog/intro-generics
- Go 之旅 — 泛型类型：https://go.dev/tour/generics/2
