## testing1：测试签名

```go
func TestDouble(t *testing.T) {
    if got := double(4); got != 8 {
        t.Errorf("double(4) = %d, want 8", got)
    }
}
```

**为什么可行**

- `go test` 会构建一个函数列表，其中的函数名为 `TestXxx` 且接收单个
  `*testing.T`。不带 `*` 的 `testing.T` 指代结构体本身，运行器无法传入，
  因此它拒绝构建该包。

**常见错误**

- 修改名字而不是类型。`testDouble(t *testing.T)` 能编译，`go test`
  会报告 `ok`，因为它运行了零个测试。`go test -v` 会列出它运行的每个测试，
  缺少哪个就很容易发现。

**关键细节：** `*testing.T` 是一个测试的共享状态：它的失败标志、日志、
清理函数。这就是为什么你写的每个辅助函数都接收指针，绝不接收副本。

**另见：** testing2 · testadv1（子测试）· [章节](../README.md)

**参考资料**

- pkg.go.dev：testing：https://pkg.go.dev/testing
