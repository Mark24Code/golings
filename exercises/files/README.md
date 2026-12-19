# 文件

Go 中的文件 I/O 有两个决定：把整个文件读入内存，还是流式处理。
标准库让两者都能一行搞定，而选错正是让一个在 2 KB 测试数据上运行良好的服务
在 2 GB 日志上崩溃的原因。

这里的一切都建立在 `stdlib_essentials` 章节中的 `io.Reader`/`io.Writer`
接口之上，这也是为什么同一份代码能用于文件、网络连接，或测试中的
`strings.Reader`。

## 1. 整文件：`os.ReadFile` / `os.WriteFile`

```go
err := os.WriteFile(path, []byte(content), 0o644)
data, err := os.ReadFile(path)
```

`files1`。没有 `Open`，没有 `defer Close`，也没有容易出错的循环——文件在调用内部
被打开、处理和关闭。对于配置文件、测试数据，以及任何已知很小的内容，这是正确的选择。

`0o644` 是 Unix 权限模式，仅在文件被创建时应用：属主可读写，其他人只读。
敏感内容用 `0o600`。在 Windows 上只认只读位。

注意 API 的代际：这些是 `os.ReadFile`/`WriteFile`（Go 1.16+），而不是
更早的 `ioutil.ReadFile`——`io/ioutil` 包已弃用，其内容已移入 `os` 和 `io`。

## 2. 流式：`bufio.Scanner`

```go
scanner := bufio.NewScanner(r)
for scanner.Scan() {
    line := scanner.Text()      // 这一行，不含换行符
    …
}
if err := scanner.Err(); err != nil {   // 永远不要跳过这一步
    return err
}
```

`files2`。`Scan()` 前进，在 EOF **或发生错误时**返回 false——这就是为什么
`scanner.Err()` 不是可选的：没有它，读取失败会悄无声息地看起来像文件很短。

无论输入多大，内存占用都保持平稳，因为一次只持有一行。正是这一特性让它
成为日志、CSV 和 stdin 的默认选择。

两个值得了解的旋钮：

- **`scanner.Buffer(buf, max)`** —— 默认最大 token 为 64 KB，更长的行会让
  扫描以 `bufio.ErrTooLong` 停止。对于有长行的格式（比如 JSONL），请特意调高它。
- **`scanner.Split(bufio.ScanWords)`** —— 或者 `ScanRunes`，或者自定义的
  `SplitFunc`。按行切分只是默认行为。

`scanner.Text()` 每行分配一个字符串；`scanner.Bytes()` 返回内部缓冲区，
它只在下一次 `Scan` 之前有效。

## 3. 完整形式，以及为什么 `defer f.Close()` 不够

```go
f, err := os.Open(path)      // 只读；os.Create 会截断，OpenFile 更显式
if err != nil {
    return err
}
defer f.Close()
```

先打开，**检查错误，然后**再 defer 关闭——先 defer 会在 nil 文件上调用
`Close`。这是 `defer` 章节的规则，但在这里有真实后果。

对于**写入**，延迟的 `Close` 是不够的：`Close` 可能失败（磁盘已满、刷新错误），
而延迟调用会丢弃它的错误。当写入必须持久化时，要捕获它：

```go
func save(path string, data []byte) (err error) {
    f, err := os.Create(path)
    if err != nil {
        return err
    }
    defer func() { err = errors.Join(err, f.Close()) }()
    _, err = f.Write(data)
    return err
}
```

带缓冲的写入器还需要一步：`bufio.Writer` 会把数据留在内存中直到
`Flush()`，所以未刷新的缓冲区意味着文件被静默截断。

## 4. 路径，以及测试文件代码

```go
filepath.Join(dir, "note.txt")     // 符合操作系统习惯的分隔符 — 绝不要 "dir" + "/" + name
filepath.Ext(name)                  // ".txt"
os.MkdirAll(dir, 0o755)
```

使用 `path/filepath`（能感知操作系统）而不是 `path`（始终使用正斜杠；用于
URL 和嵌入式 FS）。

测试可以使用 `t.TempDir()`，它会创建一个目录，并在测试结束时将其以及其中
所有内容一并删除，无需清理代码，也不会造成测试间相互干扰。这正是 `files1`
的测试所使用的方式。

对于只*读取*的代码，接收 `fs.FS` 而不是路径可以让它便于用 `fstest.MapFS`
测试，也能与 `embed` 配合使用：

```go
func Load(fsys fs.FS, name string) ([]byte, error) { return fs.ReadFile(fsys, name) }
```

## 常见陷阱

- **对无界文件调用 `os.ReadFile` 是内存炸弹。** 请改用流式处理。
- **`scanner.Err()` 是必须的** —— 否则错误看起来像 EOF。
- **扫描器默认的 token 上限是 64 KB。**
- **`scanner.Bytes()` 只在下一次 `Scan` 之前有效。** 需要保留就复制。
- **写入器上延迟的 `Close` 会吞掉错误**，而未刷新的 `bufio.Writer`
  会丢失数据。
- **在错误检查*之后*再 defer 关闭。**
- **先检查后打开是竞态** —— 先 `os.Stat` 再 `os.Open` 可能在你打开时
  已经不正确了。直接打开并处理错误，使用 `errors.Is(err, fs.ErrNotExist)`。
- **用 `filepath.Join` 构建路径**，而不是字符串拼接。

## 练习列表

- **files1** — 用整文件调用写入一个文件再读回来。
- **files2** — 用 `bufio.Scanner` 逐行统计行数。

## 来源参考

- [pkg.go.dev：os](https://pkg.go.dev/os) ·
  [bufio.Scanner](https://pkg.go.dev/bufio#Scanner) ·
  [path/filepath](https://pkg.go.dev/path/filepath) ·
  [io/fs](https://pkg.go.dev/io/fs)
- [Go 1.16 发布说明：io/ioutil 弃用](https://go.dev/doc/go1.16#ioutil)
- [pkg.go.dev：testing.T.TempDir](https://pkg.go.dev/testing#T.TempDir) ·
  [testing/fstest](https://pkg.go.dev/testing/fstest)

**下一章：[http_client](../http_client/) →** — 在网络上践行同样的读取器与
关闭器准则。
