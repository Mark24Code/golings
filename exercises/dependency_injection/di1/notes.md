## di1 — 注入 io.Writer

```go
func Greet(w io.Writer, name string) {
    fmt.Fprintf(w, "Hello, %s!", name)
}
```

**为什么可行**

- `fmt.Fprintf` 将格式化文本写入任何 `io.Writer`。把目标作为参数意味着生产
  环境可以传入 `os.Stdout`，而测试传入 `*bytes.Buffer` 并读回写入的内容。

**底层原理**

- `io.Writer` 只有一个方法 —— `Write([]byte) (int, error)` —— 文件、缓冲区、
  网络连接、gzip 包装器和 `httptest` 记录器都满足它。依赖尽可能小的接口，正是
  让替换变得免费的原因。

**常见错误**

- 改用 `fmt.Printf`，然后在测试中通过替换 `os.Stdout` 来捕获标准输出。它能
  工作，在并行测试下存在竞态，而且没有必要 —— 加一个参数只多几个字符，却消除
  了问题。

**关键细节：**注意 `Fprintf` / `Printf` / `Sprintf` 三兄弟：`F` 写入 writer，
无前缀写入 stdout，`S` 返回字符串。在这里选择 `F` 就是依赖注入的全部。

**另见：**di2（注入时钟）· di3（构造函数注入）·
mock1（对替身进行断言）· [本章](../README.md)

**参考资料**

- pkg.go.dev — io.Writer：https://pkg.go.dev/io#Writer ·
  fmt.Fprintf：https://pkg.go.dev/fmt#Fprintf
- Go 代码评审意见 — 接口：https://go.dev/wiki/CodeReviewComments#interfaces
