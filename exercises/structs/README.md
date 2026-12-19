# 结构体

结构体是一组固定的命名字段，排列在一块内存中。这就是全部概念，也是 Go 为数据
建模的主要方式——没有类、没有继承、没有构造函数。类型就是它的字段；行为通过方法
单独挂载；而复用来自把结构体**嵌入**另一个结构体，而不是来自继承层次。

这三个练习构建一个 `Person`：声明它的字段、把第二个结构体嵌入其中，并挂载一个方法。

## 1. 声明、构造、比较

```go
type Person struct {
    name string
    age  int
}

p := Person{name: "John", age: 42}   // 带字段名 — 总是优先使用
q := Person{"John", 42}              // 位置式 — 脆弱，避免使用
var z Person                          // 零值：name ""、age 0
```

带字段名的字面量在新增或重排字段后仍然可用；位置式字面量则会静默或明显地出错。
零值就是每个字段的零值，所以 `Person` 无需构造函数就能直接使用——Go 的惯例是
只有在构造确实有事可做时才写 `NewX` 函数。

字段名遵循与其他所有标识符相同的导出规则：`name` 是包内私有的，`Name` 对其他包
可见。这一个字母也决定了 `encoding/json` 能否看到该字段。

当结构体的所有字段都可比较时，结构体本身也可以使用 `==` 进行**比较**，而且它们是
**值**：赋值或传递时会复制每个字段。

## 2. 内存布局

字段按声明顺序排列，并在中间插入填充字节以满足每个字段的对齐要求：

```ascii
type S struct {          字节
    a bool               [a][pad pad pad pad pad pad pad]
    b int64              [........ b ........]
    c bool               [c][pad pad pad pad pad pad pad]
}                        = 24 bytes

type T struct {          按大小重排
    b int64              [........ b ........]
    a bool               [a][c][pad pad pad pad pad pad]
    c bool
}                        = 16 bytes
```

同样的三个字段、同样的类型，大小却不同——编译器不会替你重排字段。这很少造成
影响，偶尔影响很大（数百万个实例、缓存压力）。`unsafe.Sizeof` 和
`go vet -vettool` 中的 `fieldalignment` 会在有影响时告诉你。

## 3. 嵌入：没有继承的组合

```go
type ContactDetails struct {
    phone string
}

type Person struct {
    name string
    age  int
    ContactDetails          // 嵌入：没有字段名
}

p := Person{name: "John", ContactDetails: ContactDetails{phone: "+01"}}
p.phone                     // 提升 — p.ContactDetails.phone 的简写
```

嵌入字段是一个真实的字段，它的**名字就是它的类型名**。它的字段和方法会被*提升*：
可以在外层结构体上直接访问，就像它们是在那里声明的一样。`structs2` 正是这种情况——
注意字面量仍然用类型名来初始化它，因为那就是该字段的名字。

提升是一种查找规则，而不是继承。没有子类型关系：`Person` 不是 `ContactDetails`，
不能赋值给后者，也没有任何东西被覆写。如果外层结构体声明了自己的 `phone` 字段，
较浅的那个胜出，而内层的仍然可以通过 `p.ContactDetails.phone` 访问。同一深度上的
歧义提升不会被提升——只有当你使用歧义名称时才会得到编译错误。

嵌入*接口*是让类型低成本获得默认行为的方式（嵌入 `io.Reader` 的结构体通过委托满足
`io.Reader`），`interfaces` 章节会讲到这一点。

## 4. 方法让类型真正有价值

```go
func (p Person) FullName() string {
    return p.firstName + " " + p.lastName
}
```

接收者 `(p Person)` 使它成为方法而不是函数。方法定义在结构体定义之外，可以分散在
包内多个文件中，也正是结构体能够满足接口的原因。值接收者和指针接收者之间的选择是
`methods` 章节的全部主题——也是设计任何类型时需要做对的第一件事。

## 5. 标签，以及面向反射的一面

```go
type User struct {
    Name  string `json:"name"`
    Email string `json:"email,omitempty"`
}
```

标签是附加在字段上的字符串字面量，编译器看不到它，在运行时通过反射读取。
`encoding/json`、数据库映射器和校验器都在使用它们。它们是不透明文本：一个拼写
错误（`jsonn:"name"`）会静默失败，所以开启 `go vet` 的 `structtag` 检查很有必要。

## 常见陷阱

- **位置式字面量会在字段变化时出错。** 使用带字段名的字面量。
- **结构体在赋值和每次调用时都会复制。** 对于大结构体，或任何带互斥锁的
  结构体，请传指针。
- **绝不要复制包含 `sync.Mutex` 的结构体**——副本会得到自己的锁。
- **未导出字段对 `encoding/json` 和其他包不可见**；大写字母就是 API。
- **可比较性是全有或全无的**：一个切片、映射或函数字段就会让整个结构体
  不可比较，`==` 停止编译。
- **嵌入不是继承。** 没有覆写、没有子类型、没有虚分派——只是提升的名字。
- **`struct{}{}` 是零大小值**，是惯用的集合元素
  （`map[string]struct{}`）和通道信号。

## 练习列表

- **structs1**——声明测试构造时所需的字段。
- **structs2**——嵌入 `ContactDetails`，让 `person.phone` 被提升，而不是嵌套
  访问。
- **structs3**——挂载一个 `FullName()` 方法，用单个空格连接两个名字并返回。

## 参考资料

- [Go spec: Struct types](https://go.dev/ref/spec#Struct_types) ·
  [Selectors](https://go.dev/ref/spec#Selectors) — 完整的提升规则
- [Effective Go: Embedding](https://go.dev/doc/effective_go#embedding)
- [Go blog: JSON and Go](https://go.dev/blog/json) — 标签的用途
- [pkg.go.dev: unsafe.Sizeof](https://pkg.go.dev/unsafe#Sizeof) — 测量
  布局和填充
- [A Tour of Go: Structs](https://go.dev/tour/moretypes/2)

**下一章：[pointers](../pointers/) →**——函数如何访问调用者持有的结构体，
而不是它的副本。
