## binary4 — 使用 io.ReaderAt 随机访问

```go
offset := int64(n-1) * int64(pageSize)
size := pageSize
if n == 1 {
    offset, size = fileHeaderSize, pageSize-fileHeaderSize
}
page := make([]byte, size)
_, err := io.ReadFull(io.NewSectionReader(ra, offset, int64(size)), page)
```

**为什么可行**

- `io.ReaderAt` 在**绝对偏移**处读取，并且不保存游标。这就是它与 `io.Reader` 的
  全部区别：不需要 seek，没有共享位置，所以多个 goroutine 可以同时读取同一个文件
  的不同页，无需加锁。`*os.File` 和 `*bytes.Reader` 都实现它。

**底层原理**

- 分页布局是磁盘上 B 树的工作方式：固定大小的页让引擎可以计算地址而不是扫描，
  也让操作系统的页缓存来负责缓存。SQLite 的第 1 页确实在其内容之前带有一个 100
  字节的文件头，而且页确实是从 1 开始编号的——这个差一错误在格式里，不在你的代码里。

**常见错误**

- 信任返回的字节数。`ReadAt` 可能返回少于请求的字节数，同时错误为 nil；把它包装
  进 `io.ReadFull`（直接包装，或通过 `io.NewSectionReader`）会把读短的页变成错误，
  而不是一条只解码了一半的记录。

**关键细节：** `io.NewSectionReader(ra, off, n)` 给你一个限制在一页范围内的
reader——同时是 `io.Reader` 和 `io.ReaderAt`——因此针对 `io.Reader` 编写的页解码器
在物理上无法读到其页之外。

**另见：** binary1（解码页里的内容）· files1（`os.ReadFile`）·
[本章](../README.md)

**参考资料**

- pkg.go.dev — io.ReaderAt: https://pkg.go.dev/io#ReaderAt
- SQLite 文件格式 §1.2（页，从 1 开始编号）: https://www.sqlite.org/fileformat.html
