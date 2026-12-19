## functions2 — 参数需要声明类型

```go
func callMe(num int) {
    for n := 0; n <= num; n++ {
        fmt.Printf("Num is %d\n", n)
    }
}
```

**为什么可行**

- `func callMe(num)` 命名了一个没有类型的参数。Go 会从初始化器推断*变量*的
  类型，但参数没有初始化器——签名是它类型唯一可能的来源。

**常见错误**

- 期望从调用处推断类型。`callMe(10)` 看起来提供了足够的信息，但签名是只编译
  一次的契约，与谁调用它无关——否则每个调用者都能重新定义该函数的含义。

**关键细节：** 共享同一类型的参数可以共享类型标注：
`func add(a, b int) int` 与 `func add(a int, b int) int` 相同。而且类型写在
名字*之后*——这种顺序让 Go 的声明从左到右阅读，而不是像 C 那样螺旋式阅读。

**另见：** functions3（参数个数） · functions4（返回类型） ·
[本章](../README.md)

**参考资料**

- Go spec — Function types: https://go.dev/ref/spec#Function_types
- Go by Example — Functions: https://gobyexample.com/functions
