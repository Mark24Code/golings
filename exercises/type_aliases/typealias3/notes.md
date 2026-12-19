## typealias3 — 别名是同一个类型

```go
type MyByte = byte // 注意 = ：这是别名，不是新类型

var m MyByte = 65
asByte(m) // 无需转换即可当作 byte 传递
```

**为什么可行**

- 有了 `=`，`MyByte` 是 `byte` 的第二个**名字**，而不是新类型。两者在任何地方
  都可互换——参数、赋值、方法集、接口满足。没有 `=` 它就是定义类型，调用需要
  `byte(m)`。

**深入理解**

- 别名在类型检查期间就被解析掉，不会进入类型系统：
  `reflect.TypeOf(m)` 报告 `uint8`。你已经在使用好几个了——
  `byte` 本身就是 `uint8` 的别名，`rune` 是 `int32` 的别名，`any` 是
  `interface{}` 的别名。

**常见错误**

- 想用别名来增加安全性。它不增加任何安全性：别名无法与它所命名的类型区分，
  也不能携带新方法。当你想要编译器阻止混淆时，请定义类型（去掉 `=`）。

**关键细节：** 别名主要是为了**在包之间移动类型**而不破坏调用者——
在迁移期间留下 `type OldName = newpkg.NewName`。从 Go 1.24 起它们还可以带
类型参数，这为长泛型类型命名很方便。

**另见：** typealias1（定义类型） · typealias2（方法） ·
primitive_types4（`byte`/`rune` 是别名） · [本章](../README.md)

**参考资料**

- Go spec — Alias declarations: https://go.dev/ref/spec#Alias_declarations
- Go blog — Alias names: https://go.dev/blog/alias-names
