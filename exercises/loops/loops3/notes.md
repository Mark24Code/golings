## loops3：`continue` 与 `break`

```go
for i := 0; i < len(nums); i++ {
    if nums[i] == 0 {
        continue
    }
    if nums[i] < 0 {
        break
    }
    total += nums[i]
}
```

**为什么可行**

- `continue` 跳过本次迭代的剩余部分；循环的后置语句
  （`i++`）仍会运行。`break` 离开循环，因此第一个负数
  之后的任何内容都不会被加上。

**常见错误**

- 把检查放在 `total += nums[i]` 之后。负数会在循环停止之前
  被加进去。

**关键细节：** 零本来也加不了什么，所以这里的 `continue` 只是让意图
更明确。在真实代码中，它通常会跳过一些昂贵的工作，比如在解析前
跳过空行。

**另见：** loops2 · range3 · [章节](../README.md)

**参考资料**

- Go 语言规范，Break 语句：https://go.dev/ref/spec#Break_statements
- Go 语言规范，Continue 语句：https://go.dev/ref/spec#Continue_statements
