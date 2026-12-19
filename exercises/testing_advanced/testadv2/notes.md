## testadv2 — 模糊测试发现 UTF-8 缺陷

```go
func reverse(s string) string {
    r := []rune(s)
    for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
        r[i], r[j] = r[j], r[i]
    }
    return string(r)
}
```

**为什么可行**

- 反转**字节**会把多字节 UTF-8 字符拆开，产生无效字符串 —— `"Hello, 世界"`
  会变成乱码。先转换为 `[]rune` 则反转完整的码点，因此结果往返一致且保持
  有效。

**底层原理**

- 模糊测试陈述了一条对每个输入都必须成立的**性质**，工具链生成输入试图打破
  它。种子语料库（`f.Add`）在普通 `go test` 期间运行；`go test -fuzz=FuzzReverse`
  开始生成新输入。失败的输入会写入 `testdata/fuzz/`，在那里成为永久的
  回归测试。

**常见错误**

- 编写非确定性的模糊测试目标 —— 其中的随机性或时间因素会让发现的失败无法
  复现，这就削弱了语料库的作用。

**关键细节：**这里的两条性质是经典组合：**往返**（round trip）
（`reverse(reverse(s)) == s`）与**不变量**（invariant）（`utf8.ValidString`）。
两者都无需知道答案即可检查，这正是基于性质的测试能奏效的原因，而表驱动测试
则需要你写出期望输出。

**另见：**strings2（字节与 rune）· testadv1（表驱动测试）·
logingest7（对解析器做模糊测试）· [本章](../README.md)

**参考资料**

- Go — 模糊测试教程：https://go.dev/doc/tutorial/fuzz
- pkg.go.dev — testing.F：https://pkg.go.dev/testing#F
