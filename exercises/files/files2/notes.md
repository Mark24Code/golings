## files2 — 使用 bufio.Scanner 进行流式读取

```go
func countLines(r io.Reader) int {
    scanner := bufio.NewScanner(r)
    n := 0
    for scanner.Scan() {
        n++
    }
    return n
}
```

**为什么可行**

- `Scan()` 前进到下一行，没有更多行时返回 false，因此这个循环在内存中
  从不同时持有超过一行。`scanner.Text()` 返回该行，已去除换行符。

**底层原理**

- `Scan` 在 EOF **或发生错误时**返回 false，这就是为什么真实代码随后会检查
  `scanner.Err()` —— 没有它，读取失败与文件较短无法区分。注意这个计数版本
  并没有检查，对于 `strings.Reader` 来说没问题，但对于网络流则不行。

**常见错误**

- 撞上 64 KB 的默认 token 上限。更长的行会让扫描以 `bufio.ErrTooLong`
  停止——对于 JSONL 等格式，请用 `scanner.Buffer(buf, max)` 特意调高它。

**关键细节：** 切分函数是可配置的——`scanner.Split(bufio.ScanWords)`
或 `ScanRunes`，或你自己的 `SplitFunc`。而 `scanner.Bytes()` 可以避免
每行的字符串分配，但只在下一次 `Scan` 之前有效。

**另见：** files1（整文件）· stdlib2（`io.Reader`）· strings2 ·
logingest7（解析不可信的行）· [章节](../README.md)

**参考资料**

- pkg.go.dev — bufio.Scanner：https://pkg.go.dev/bufio#Scanner
- Go by Example — 行过滤器：https://gobyexample.com/line-filters
