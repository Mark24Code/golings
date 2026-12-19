## morefn1 — 递归需要基本情况

```go
func factorial(n int) int {
    if n <= 1 {
        return 1 // 基本情况：停止递归
    }
    return n * factorial(n-1)
}
```

**为什么可行**

- 每次调用都把 `n` 减一，直到到达基本情况，它不递归直接返回。
  然后栈回溯展开，在返回途中相乘：
  `4 * (3 * (2 * 1))`。

**底层原理**

- 每次调用都有自己的帧，保存自己的 `n`。goroutine 以 2 KB 的栈开始，
  运行时通过分配更大的栈并复制来增长它，所以深度受限于一个上限
  （64 位为 1 GB），而不是很小的固定数量。Go **不做**尾调用消除：
  `return f(n-1)` 仍然消耗一帧。

**常见错误**

- 参数永远达不到的基本情况——从奇数 `n` 递归 `n-2`，或者
  忘记 `n <= 1` 只测试 `n == 1`。结果不是挂起，而是在达到栈上限后
  `fatal error: stack overflow`。

**关键细节：** 把递归用于真正递归的结构——树、目录遍历、
解析器。线性序列写成循环更清晰也更廉价。

**另见：** morefn2（可变参数）· functions4（返回类型）·
[章节](../README.md)

**参考资料**

- Go 语言规范 — 函数声明：https://go.dev/ref/spec#Function_declarations
- Go by Example — 递归：https://gobyexample.com/recursion
