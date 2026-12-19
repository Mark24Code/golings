## reflect2 — 遍历结构体的字段

```go
func walk(x any, fn func(string)) {
    v := reflect.ValueOf(x)
    for i := 0; i < v.NumField(); i++ {
        if f := v.Field(i); f.Kind() == reflect.String {
            fn(f.String())
        }
    }
}
```

**为什么可行**

- `reflect.ValueOf` 给出一个覆盖接口内具体值的 `reflect.Value`；
  `NumField`/`Field(i)` 枚举结构体的字段，`Kind` 检查挑出字符串字段。

**底层原理**

- 字段*元数据*位于类型一侧：`v.Type().Field(i)` 返回一个 `StructField`，
  包含 `Name`、`Tag`（`f.Tag.Get("json")`——这正是 `encoding/json` 读取
  标签的方式）以及是否导出。**未导出字段不能通过 `Interface()` 读取，也完全
  不能设置**，这就是 JSON 忽略小写字段的原因。

**常见错误**

- 对非结构体调用 `NumField`。它会 panic——真实代码会先检查
  `v.Kind() == reflect.Struct`，并在查找字段前用 `v.Elem()` 解引用指针。

**关键细节：** 要通过反射*修改*值，值必须是可寻址的：传入指针，调用
`.Elem()`，并检查 `CanSet()`。对普通值调用 `reflect.ValueOf(x)` 持有的是
副本，永远不可设置——Go 的按值传递规则透过反射 API 显现出来。

**另见：** reflect1（`Kind`）· stdlib1（标签的实际应用）· structs1 ·
unsafe1（不用反射查看布局）· [本章](../README.md)

**参考资料**

- pkg.go.dev — reflect.Value: https://pkg.go.dev/reflect#Value ·
  StructTag: https://pkg.go.dev/reflect#StructTag
- Go blog — The Laws of Reflection: https://go.dev/blog/laws-of-reflection
