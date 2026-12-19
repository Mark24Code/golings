## structs2 — 嵌入会提升字段

```go
type ContactDetails struct {
    phone string
}

type Person struct {
    name string
    age  int
    ContactDetails // 嵌入 — 没有字段名
}

person.phone // 提升：person.ContactDetails.phone 的简写
```

**为什么可行**

- 嵌入字段仅通过**类型**来声明。它的字段和方法会被*提升*到外层结构体上，
  所以 `person.phone` 无需写出内层结构体即可解析。

**深入理解**

- 提升是名称查找规则，不是继承。嵌入值是真实的字段，其名字**就是它的类型名**——
  这就是为什么字面量仍然写成 `ContactDetails: ContactDetails{…}`。选择器查找
  从最浅层开始，所以直接声明在 `Person` 上的 `phone` 字段会胜出，内层的那个仍然
  可以通过 `person.ContactDetails.phone` 访问。

**常见错误**

- 以为存在子类型关系。`Person` **不是** `ContactDetails`，不能传递给需要后者的
  地方；没有任何东西被覆写，也没有任何东西是虚分的。相反，嵌入*接口*确实会让
  外层类型满足该接口。

**关键细节：** 被提升的**方法**才是嵌入重要的原因——嵌入 `sync.Mutex` 的结构体会
拥有 `Lock`/`Unlock` 作为自己的方法，这也是 `sync1` 风格类型的常见写法。

**另见：** structs1 · structs3 · interfaces4（嵌入接口） ·
[本章](../README.md)

**参考资料**

- Go spec — Selectors (promotion rules): https://go.dev/ref/spec#Selectors
- Effective Go — Embedding: https://go.dev/doc/effective_go#embedding
