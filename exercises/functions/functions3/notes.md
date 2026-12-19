## functions3 — 传入签名所声明的参数

```go
func main() {
    call_me(5)
}

func call_me(num int) { … }
```

**为什么可行**

- `call_me` 接受一个 `int`，所以不传参数调用它会得到
  `not enough arguments in call to call_me`。提供一个值即可满足签名。

**常见错误**

- 寻找默认值——`func call_me(num int = 10)`。Go 没有默认参数、没有可选参数、
  也没有重载：一个名字，一个签名，精确的参数个数。

**关键细节：** 当函数确实需要可选配置时，Go 会使用配置结构体或函数式选项模式
（`func(*Server)`），而不是不断增长参数列表。唯一内置的灵活性是可变参数
（`nums ...int`），它接受零个或多个值——morefn2。

**另见：** functions2（参数类型） · morefn2（可变参数） ·
di1（传入协作者） · [本章](../README.md)

**参考资料**

- Go spec — Calls: https://go.dev/ref/spec#Calls
- Go by Example — Functions: https://gobyexample.com/functions
