## loops2：while 循环就是 `for`

```go
func halvings(n int) int {
    steps := 0
    for n > 1 {
        n /= 2
        steps++
    }
    return steps
}
```

**为什么可行**

- `for n > 1` 在每次迭代之前检查条件，与其他语言中的
  `while (n > 1)` 完全一样。每一轮都会将 `n` 减半，因此条件
  保证会变为假。

**常见错误**

- 忘记 `n /= 2`。条件永远不变，测试会挂起直到
  golings 将其超时。

**关键细节：** 在函数内修改 `n` 是安全的。Go 按值传递
参数，因此调用者的变量不受影响。

**另见：** loops1 · loops3 · [章节](../README.md)

**参考资料**

- Go 语言之旅，“For is Go's 'while'”：https://go.dev/tour/flowcontrol/3
