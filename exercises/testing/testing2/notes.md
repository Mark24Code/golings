## testing2：检查就是一个 `if`

```go
func TestAbs(t *testing.T) {
    got := abs(-3)
    if got != 3 {
        t.Errorf("abs(-3) = %d, want 3", got)
    }
}
```

**为什么可行**

- `t.Errorf` 不做任何比较。它记录一次失败和一条消息。
  `if` 才是断言，Go 没有内置的 `assert` 来替代它。

**常见错误**

- 删掉 `t.Errorf` 来让测试通过。测试是通过了，但它完全不再检查
  `abs`。把 `abs` 改成 `return n`，确认测试会失败。

**关键细节：** 消息格式 `abs(-3) = 3, want 3`（输入、实际值、期望值）
是 Go 的约定。它读起来像一句话，让你不用打开文件就知道该修什么。

**另见：** testing1 · testing3 · [章节](../README.md)

**参考资料**

- Go Code Review Comments，有用的测试失败消息：https://go.dev/wiki/CodeReviewComments#useful-test-failures
