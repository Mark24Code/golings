## range3 — 用 range 过滤

```go
evenNumbers := []int{}
for _, n := range numbers {
    if n%2 == 0 {
        evenNumbers = append(evenNumbers, n)
    }
}
```

**为什么可行**

- 遍历每个值，测试它，把通过的用 `append` 追加到第二个切片。结果必须
  赋回去——`append` 返回新的头部。

**底层原理**

- `range` 在第一次迭代之前对遍历对象**只求值一次**，所以循环遍历的
  是循环开始时的 `numbers`。在循环体内向*另一个*切片追加（如这里）
  没问题；向正在遍历的那个切片追加则不会延长循环。

**常见错误**

- 修改循环变量并期望源数据改变。`n` 是元素的**副本**——`n = 0`
  什么也不会改变。若要原地修改，请通过索引写入（`numbers[i] = 0`）。

**关键细节：** 从 Go 1.22 起，每次迭代都有**全新的**循环变量，
因此在闭包或 goroutine 中捕获 `n` 会捕获该次迭代的值。旧的
`n := n` 遮蔽行不再需要；旧代码和旧博客文章早于这一变化。

**另见：** range1 · slices3（`append`） · concurrent1（goroutine 中的
循环变量） · [本章](../README.md)

**参考资料**

- Go 规范 —— 带 range 子句的 for 语句：https://go.dev/ref/spec#For_range
- Go 博客 —— 在 Go 1.22 中修复 for 循环：https://go.dev/blog/loopvar-preview
