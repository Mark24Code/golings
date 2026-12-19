## stdlib1 — JSON 结构体标签

```go
type User struct {
    Name string `json:"full_name"`
    Age  int    `json:"user_age"`
}
```

**为什么可行**

- `encoding/json` 默认使用字段名；标签会重命名它映射到的键。传入的 JSON 使用
  `full_name`/`user_age`，所以没有标签时两个字段都不会被填充。

**底层原理**

- 封送会通过反射遍历结构体，所以**只有导出字段是可见的**。小写字段会被静默
  跳过——不报错、没有键。解码时的匹配不区分大小写，所以 `Name` 本来就能
  接受 `"name"`；这里需要标签是因为键的差异不止大小写。

**常见错误**

- 把值传给 `Unmarshal`。它需要一个指针（`&u`）来写入，传值会在运行时失败，
  报错为 `json: Unmarshal(non-pointer main.User)`。

**关键细节：** 其他标签选项：`json:"-"` 从不编码该字段，
`json:"name,omitempty"` 在为空时省略它，`json:",string"` 把数字编码为 JSON
字符串。格式错误的标签会静默失效——`go vet` 的 `structtag` 检查能抓到它。

**另见：** stdlib7（`omitzero`）· structs1（字段基础）· reflect2（如何读取
标签）· [本章](../README.md)

**参考资料**

- pkg.go.dev — encoding/json: https://pkg.go.dev/encoding/json
- Go blog — JSON and Go: https://go.dev/blog/json
