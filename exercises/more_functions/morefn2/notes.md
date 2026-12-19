## morefn2 — 可变参数与展开

```go
func sum(nums ...int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}

sum(1, 2, 3)   // 6
sum(nums...)   // 展开已有的切片
```

**为什么可行**

- 在函数内部 `nums` 是普通的 `[]int`，所以 `range` 可以对其求和。
  在调用点编译器把参数收集成那个切片——而 `sum()`
  传入的是 `nil` 切片，`range` 零次，结果为 0，无需特殊情况。

**底层原理**

- 调用点的 `slice...` 传入已有切片**而不复制**：
  函数接收的头部指向同一个底层数组，所以写入
  `nums[0]` 会修改调用者的数据。如果函数保留或修改它，
  请用 `slices.Clone` 复制。

**常见错误**

- 写 `sum(nums)` 而不是 `sum(nums...)` ——在期望 `int` 的地方传入一个 `[]int`。
  这个编译器能抓住；上面提到的别名问题则不能。

**关键细节：** 可变参数必须是**最后一个**，而且只能有一个。
这正是 `fmt.Printf(format string, a ...any)` 和 `append(s, vals...)` 的
声明方式——这个机制就在任何人写的第一行 Go 里。

**另见：** morefn1（递归）· slices4（`append` 和底层数组）·
functions3（其他情况下参数个数固定）· [章节](../README.md)

**参考资料**

- Go 语言规范 — 向 ... 参数传递实参：https://go.dev/ref/spec#Passing_arguments_to_..._parameters
- pkg.go.dev — slices.Clone：https://pkg.go.dev/slices#Clone
