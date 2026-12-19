## errors4 — 将 panic 恢复为错误

```go
func safeRun(fn func()) (err error) {
    defer func() {
        if r := recover(); r != nil {
            err = fmt.Errorf("recovered: %v", r)
        }
    }()
    fn()
    return nil
}
```

**为什么可行**

- panic 沿栈展开并运行 deferred 调用。其中一个调用里的 `recover()` 会停止
  展开并返回 panic 值；赋值给**具名返回值** `err` 让 `safeRun` 返回错误而不
  是死亡。

**底层原理**

- 三个要求缺一不可：`recover()` 必须**由 deferred 函数直接调用**（再嵌套
  一层就会返回 `nil`）；返回值必须**具名**，否则闭包无处赋值；并且
  `return x` 会在 defer 运行*之前*赋值返回值，正因如此闭包才能覆盖它。

**常见错误**

- 把 panic/recover 当作控制流。它用于**程序员错误**——被破坏的不变量、
  不可能的状态——而不是文件缺失或请求错误。返回错误成本更低、在签名中可见、
  且可检查。

**关键细节：** panic 值是 `any`，所以格式化它（`%v`），而不是把它当作
error 处理。另外**任意** goroutine 中的 panic 都会杀死进程——`main` 中的
`recover` 救不了 worker 中的 panic，因此每个需要保护的 goroutine 都需要
自己的 recover。

**另见：** defer1（具名返回值）· defer2 · errors1 · safety3（误用通道导致的
panic）· [本章](../README.md)

**参考资料**

- Go blog — Defer, Panic, and Recover: https://go.dev/blog/defer-panic-and-recover
- Go spec — Handling panics: https://go.dev/ref/spec#Handling_panics
