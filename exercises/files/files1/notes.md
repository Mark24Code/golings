## files1 — 整文件读写

```go
func saveAndLoad(path, content string) (string, error) {
    if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
        return "", err
    }
    data, err := os.ReadFile(path)
    if err != nil {
        return "", err
    }
    return string(data), nil
}
```

**为什么可行**

- `os.WriteFile` 和 `os.ReadFile` 在单次调用中完成打开、I/O 和关闭——
  不会忘记 `defer f.Close()`，也没有部分写入的循环。

**底层原理**

- `0o644` 是 Unix 权限模式，**仅在文件被创建时**应用：属主可读写，其他人只读。
  任何敏感内容请使用 `0o600`。在 Windows 上只认只读位。

**常见错误**

- 对未知大小的文件使用它们。`os.ReadFile` 会把整个文件载入内存，
  所以 2 GB 的日志就是 2 GB 的内存分配。请用 `bufio.Scanner`（files2）
  或 `io.Copy` 进行流式处理。

**关键细节：** 这些是 `os` 版本，而不是 `ioutil` —— `io/ioutil` 在 Go 1.16 中
已弃用，其内容移入了 `os` 和 `io`。测试使用 `t.TempDir()`，它会创建一个目录，
并在测试结束时连同其中所有内容一起删除。

**另见：** files2（流式）· stdlib2（`io.Copy`）· defer2（`Open`/`Close` 形式）·
[章节](../README.md)

**参考资料**

- pkg.go.dev — os.WriteFile：https://pkg.go.dev/os#WriteFile ·
  os.ReadFile：https://pkg.go.dev/os#ReadFile
- pkg.go.dev — testing.T.TempDir：https://pkg.go.dev/testing#T.TempDir
