## testing3：测试错误路径

```go
func TestGreetEmpty(t *testing.T) {
    _, err := greet("")
    if !errors.Is(err, ErrEmptyName) {
        t.Fatalf("greet(%q) error = %v, want ErrEmptyName", "", err)
    }
}
```

**为什么可行**

- 对于空名字，错误才是结果。当错误缺失（`nil`）或者是别的错误时测试会失败，
  而 `errors.Is` 覆盖了这两种情况。

**常见错误**

- `if err == nil`。任何错误都会让它通过，包括来自与空名字毫无关系的
  bug 的错误。

**关键细节：** `TestGreet` 在错误处使用 `t.Fatalf`，因为如果 `greet` 失败了，
之后的字符串检查就毫无意义。当后续检查依赖当前检查时用 `Fatalf` 停止，
否则用 `Errorf`。

**另见：** errors2（`errors.Is`）· testing2 · mock1 · [章节](../README.md)

**参考资料**

- pkg.go.dev：testing.T.Fatalf：https://pkg.go.dev/testing#T.Fatalf
- pkg.go.dev：errors.Is：https://pkg.go.dev/errors#Is
