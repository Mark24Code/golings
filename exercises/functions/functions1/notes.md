## functions1 — 定义你调用的函数

```go
func main() {
    call_me()
}

func call_me() {}
```

**为什么可行**

- `main` 调用了 `call_me()`，但它从未被定义。添加一个 `func call_me() {}`
  就给了这个调用可以解析的目标。

**常见错误**

- 以为定义必须在调用*之前*。并非如此：编译器在检查任何函数体之前会读取包中的
  所有声明，所以文件中的顺序是自由的，没有前置声明或头文件。

**关键细节：** 这个名字不符合 Go 的规范。`call_me` 能编译，但 Go 的名字是
mixedCaps——`callMe`——而且**首字母的大小写是访问控制**：大写从包中导出，
小写则不导出。检查工具会标记下划线；编译器会强制执行大小写规则。

**另见：** functions2（参数类型） · functions3（参数个数） ·
[本章](../README.md)

**参考资料**

- Go spec — Function declarations: https://go.dev/ref/spec#Function_declarations
- Effective Go — Names: https://go.dev/doc/effective_go#names
