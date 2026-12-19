## defer1 — defer 按 LIFO 运行

```go
func order() (seq []int) {
    defer func() { seq = append(seq, 1) }()
    defer func() { seq = append(seq, 2) }()
    defer func() { seq = append(seq, 3) }()
    return // 依次运行 3, 2, 1 -> [3 2 1]
}
```

**为什么可行**

- 被推迟的调用被压入栈中，在函数返回时按**后进先出**运行。最后写的
  `defer` 最先运行，所以依次追加 1、2、3 会产生 `[3 2 1]`。

**底层原理**

- 在带**命名返回值**的函数中，`return` 分三步：给结果变量赋值，运行
  被推迟的调用，然后才真正返回。这个顺序正是这些闭包仍能向 `seq`
  追加的原因——也是被推迟的闭包能改变调用方接收到的内容的原因。

**常见错误**

- 期望 `defer fmt.Println(i)` 打印 `i` 的最终值。参数在 **`defer`
  语句执行时**求值；只有调用被延迟。把工作包进字面量可以在返回时
  读取该变量。

**关键细节：** LIFO 是清理的正确顺序——最后获取的资源最先释放，因此
在一个打开文件内部获取的锁会在文件关闭之前解锁。

**另见：** defer2（保证清理） · errors4（设置命名返回值的被推迟闭包） ·
anonymous_functions3 · [本章](../README.md)

**参考资料**

- Go 规范 —— defer 语句：https://go.dev/ref/spec#Defer_statements
- Go 博客 —— Defer、Panic 和 Recover：https://go.dev/blog/defer-panic-and-recover
