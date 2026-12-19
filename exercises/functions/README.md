# 函数

Go 中的函数会声明它的名字、参数（*连同类型*），以及它返回什么。这三者都在
编译期检查，而且都无法从调用处推断，所以这里的四个练习都是无法编译，而不是在
运行时出错——缺少类型、缺少参数、缺少返回类型。

语法背后更重要的思想是**函数是值**。函数有类型（`func(int) string`），可以存储在
变量中、作为参数传给另一个函数、从函数返回，并且——配合接收者——作为方法挂载到类型上。
从 `sort.Slice` 到 `http.HandlerFunc`，再到 Go 1.23 的 range-over-func 迭代器，
一切都建立在这个基础之上。

## 1. 声明

```go
func addNumbers(a int, b int) int {
    return a + b
}

func addNumbers(a, b int) int { … }   // 同样的东西：共享类型，只写一次
```

参数类型是必需的（`functions2` 省略了一个），并且写在名字*之后*——与变量声明中的
顺序相同，这也是 Go 的声明语法从左到右阅读、而不像 C 那样螺旋式阅读的原因。

文件中定义的顺序无关紧要：`main` 可以调用声明在它下面的函数
（`functions1`），因为编译器在检查函数体之前会读取整个包。没有前置声明，也没有头文件。

命名是一个单词的 mixedCaps，而不是 snake_case——`callMe`，不是 `call_me`。
而且首字母的大小写不是风格问题，而是**访问控制**：大写名称从包中导出，
小写名称则不导出。

## 2. 参数个数必须精确

```go
func call_me(num int) { … }

call_me()      // 编译错误：参数不够
call_me(1, 2)  // 编译错误：参数太多
```

没有默认参数，没有可选参数，没有重载。`functions3` 就是这种错误。当函数确实需要
可选配置时，Go 会采用选项结构体或函数式选项模式（`func(*Server)`），而不是添加
带默认值的参数。

唯一灵活的形式是可变参数，`nums ...int`，下一章会讲到。

## 3. 返回值：需要声明，而且常常是多个

```go
func half(n int) int          { return n / 2 }
func divide(a, b int) (int, error) { … }   // 你会写得最多的 Go 函数签名
func swap(a, b string) (string, string) { return b, a }
```

如果函数返回内容，返回类型必须在签名中声明
（`functions4` 省略了它，所以 `return a + b` 无处可去）。多返回值在这里很普通，
也正是 Go 不需要异常的原因：第二个值携带错误，调用者必须处理它。

**命名返回值**是允许的：

```go
func split(sum int) (x, y int) {
    x = sum * 4 / 9
    y = sum - x
    return          // 裸返回：返回命名的值
}
```

当这些名字能说明两个 `int` 的含义，或者某个 `defer` 需要在返回前修改结果时
（`defer1`），它们就值得使用。在长函数中使用裸返回是给人可读性挖坑——返回的值
远在 `return` 语句之外。

## 4. 函数作为值

```go
var op func(int, int) int = addNumbers   // 函数类型的变量
op(2, 3)                                  // 5

func apply(nums []int, f func(int) int) []int {   // 作为参数传入
    out := make([]int, len(nums))
    for i, n := range nums {
        out[i] = f(n)
    }
    return out
}
```

函数的类型就是它的签名——参数类型和结果类型，而不是它的名字。正是这个事实让
`sort.Slice(s, func(i, j int) bool)`、`http.HandleFunc(path, handler)` 以及通过
函数参数实现的依赖注入都能在完全不涉及接口的情况下工作。匿名函数和闭包直接建立在
此之上，见 `anonymous_functions` 章节。

## 常见陷阱

- **一切都是按值传递的。** 结构体参数会被复制；要修改调用者的值，请使用指针。
  切片和映射*看起来*像例外，因为被复制的头部指向同一份底层数据（`pointers3`
  具体展示了这一点）。
- **未使用的参数没关系；未使用的局部变量不行。** 当你必须满足一个不使用的签名时，
  把参数命名为 `_`。
- **有返回值的函数必须在每条路径上返回**——编译器会拒绝“missing return”，
  包括没有退出路径的 `for` 末尾。
- **带命名返回值的函数中，`return` 返回的是当前值**，而不是零值。
- **导出意味着大写。** 把 `Handler` 改成 `handler` 会静默地从其他所有包的
  视野中移除它。
- **`call_me` 能编译，但不是 Go 风格。** 检查工具（和审查者）会指出这一点。

## 练习列表

- **functions1**——定义 `main` 所调用的函数；文件中定义的顺序无关紧要。
- **functions2**——给参数加上它的类型。
- **functions3**——传入函数声明所要求的参数。
- **functions4**——为返回值的函数声明返回类型。

## 参考资料

- [Go spec: Function declarations](https://go.dev/ref/spec#Function_declarations) ·
  [Function types](https://go.dev/ref/spec#Function_types) ·
  [Return statements](https://go.dev/ref/spec#Return_statements)
- [Effective Go: Functions](https://go.dev/doc/effective_go#functions) — 多返回值
  和命名返回值及其理由
- [Go Code Review Comments: named result parameters](https://go.dev/wiki/CodeReviewComments#named-result-parameters)
- [A Tour of Go: Functions](https://go.dev/tour/basics/4)

**下一章：[more_functions](../more_functions/) →**——一个调用自身的函数，
以及一个接受任意多个参数的函数。
