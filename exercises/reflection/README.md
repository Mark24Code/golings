# 反射

反射是程序在不知道值的编译期类型时，检视并操作这些值的能力。在 Go 中它存在
于一个包里——`reflect`——支撑着那些*无法*用其他方式编写的东西：
`encoding/json`、数据库映射器、`fmt` 的 `%v`、校验器以及测试中的深度相等
比较。

它也是 Go 中编译器不再帮助你的部分。每个错误都会变成运行时 panic，代码更慢，
工具也无法看清你在做什么。大多数程序应该先考虑接口或类型参数——偶尔，
才需要用到它。

## 1. 三条定律

Rob Pike 在 *The Laws of Reflection* 中的阐述：

1. **反射从接口值走向反射对象。**
   `reflect.TypeOf(x)` 和 `reflect.ValueOf(x)` 接收一个 `any`，给你一个
   `Type` 和一个 `Value`。
2. **反射从反射对象回到接口值。**
   `v.Interface()` 返回一个你可以做类型断言的 `any`。
3. **要修改反射对象，值必须是可寻址且可设置的**——这意味着你必须传入一个
   *指针*。

```ascii
     any (type, data)
        │  reflect.ValueOf / TypeOf
        ▼
  reflect.Value / reflect.Type      <- 检视：Kind, NumField, Field(i)
        │  v.Interface()
        ▼
     any again  -> type assert
```

## 2. Type 与 Kind

```go
reflect.TypeOf(42).Kind()          // reflect.Int    — 类别
reflect.TypeOf(Celsius(1)).Name()  // "Celsius"      — 具名类型
reflect.TypeOf(Celsius(1)).Kind()  // reflect.Float64 — 其底层类型类别
```

`reflect1` 返回 `reflect.TypeOf(x).Kind().String()`，得到 `"int"`、
`"string"`、`"slice"`、`"map"`。容易让人混淆的区别在这里：
**Kind 是结构类别**（共有 26 种），**Type 是具体的具名类型**。
`type Celsius float64` 的 kind 是 `Float64`，type 是 `Celsius`，基于 kind
做 switch 的代码可以一次性处理基于 `float64` 的所有定义类型。

## 3. 遍历结构体

```go
v := reflect.ValueOf(x)
for i := 0; i < v.NumField(); i++ {
    f := v.Field(i)
    if f.Kind() == reflect.String {
        fn(f.String())
    }
}
```

`reflect2`。`NumField` 和 `Field(i)` 仅在 kind 为 `Struct` 时可用——对
其他任何 kind 调用都会 panic，所以真实代码会先检查
`v.Kind() == reflect.Struct`。

字段的*元数据*来自类型一侧：`v.Type().Field(i)` 返回一个 `StructField`，
包含 `Name`、`Tag`（`f.Tag.Get("json")`——JSON 标签就是这样读取的）以及
是否导出。

这就引出了最大的限制：**未导出字段只能作为不透明值读取，永远不能设置。**
对未导出字段调用 `f.Interface()` 会 panic。这就是为什么 `encoding/json`
忽略小写字段——不是策略决定，而是反射规则的后果。

## 4. 修改：可寻址性

```go
func doubleIt(p any) {
    v := reflect.ValueOf(p).Elem()    // Elem() 解引用指针
    if v.CanSet() {
        v.SetInt(v.Int() * 2)
    }
}

n := 21
doubleIt(&n)     // n 是 42
```

`reflect.ValueOf(n)` 持有的是一个**副本**，所以它永远不可设置——和 Go 中
其他地方的按值传递规则一样，只是在这里显现出来。传入指针，调用 `.Elem()`，
并在写入前检查 `CanSet()`。忘记检查会导致 panic：
`reflect: reflect.Value.SetInt using unaddressable value`。

## 5. 何时使用它——以及用什么替代

正当用途很窄且偏结构性：序列化、ORM、依赖注入、像 `reflect.DeepEqual`
这样的测试辅助函数，以及必须对其从未见过的类型工作的框架胶水代码。

其他一切现在都有更好的答案：

| 而不是反射 | 使用 |
|---|---|
| "任何具有这些方法的类型" | 接口 |
| "同一算法，多种类型" | 泛型（Go 1.18+） |
| "这是哪个具体类型？" | type switch（`interfaces3`） |
| 在测试中比较两个值 | `slices.Equal`、`maps.Equal` 或 `cmp.Diff` |

反射还有成本：每次 `ValueOf` 都有分配、无法内联、没有编译期检查。在启动
时或每个请求中还可以；在循环中则可能产生可测量的开销。

## 常见陷阱

- **`NumField`/`Field` 对非结构体 panic。** 先检查 `Kind()`。
- **未导出字段不能通过 `Interface()` 读取，也不能设置**——永远不能。
- **非指针 `Value` 永远不可设置**；传入 `&x` 并调用 `.Elem()`。
- **`Kind` 不是 `Type`。** 具名类型共享其底层类型的 kind。
- **`reflect.DeepEqual` 不是通用相等检查**——它比较未导出字段，把 `nil`
  和空切片视为不同，而且速度慢。优先使用带类型的比较。
- **反射代码在运行时失败**，因此它需要编译期代码所不需要的测试覆盖。

## 练习列表

- **reflect1** — 以字符串形式报告一个值的 `Kind`。
- **reflect2** — 遍历结构体的字段并对字符串类型的字段执行操作。

## 来源参考

- [Go blog: The Laws of Reflection](https://go.dev/blog/laws-of-reflection)
- [pkg.go.dev: reflect](https://pkg.go.dev/reflect) ·
  [reflect.Kind](https://pkg.go.dev/reflect#Kind) ·
  [StructTag](https://pkg.go.dev/reflect#StructTag)
- [Go blog: JSON and Go](https://go.dev/blog/json) — 生产环境中的反射用法

**下一篇：[unsafe_pkg](../unsafe_pkg/) →** — 再往外走一步，到了连类型系统的
保证都停止的地方。
