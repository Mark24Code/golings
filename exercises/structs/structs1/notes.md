## structs1 — 声明字段

```go
type Person struct {
    name string
    age  int
}

person := Person{name: "John", age: 42}
```

**为什么可行**

- 结构体类型就是它的字段列表。测试构造了 `Person{name: …, age: …}`，
  所以这两个字段以及它们的类型必须存在于该类型上。

**常见错误**

- 使用位置式构造——`Person{"John", 42}`。它今天能编译，但在添加或重排字段的
  那一刻就会静默出错。带字段名的字面量正是为此成为项目惯例。

**关键细节：** 结构体的零值就是每个字段的零值，所以
`var p Person` 无需构造函数即可立即使用（`""`、`0`）。以小写字母开头的字段名是
包内私有的——与支配其他所有标识符的大写字母规则相同，也决定了 `encoding/json`
能否看到它们。

**另见：** structs2（嵌入） · structs3（方法） · variables3（零值） ·
[本章](../README.md)

**参考资料**

- Go spec — Struct types: https://go.dev/ref/spec#Struct_types
- Go by Example — Structs: https://gobyexample.com/structs
