## generics1 — 一个函数，任意类型

```go
func print[T any](value T) {
    fmt.Println(value)
}

print("Hello, World!")
print(42)
```

**为什么可行**

- `[T any]` 声明了一个**类型参数**。每次调用都会按实参类型实例化该函数，
  因此一个函数体可同时服务于 `string` 和 `int` —— 编译器仍然检查每一次使用。

**底层原理**

- `T` 从实参中推断，因此调用处很少写方括号。类型推断只基于实参：仅出现在结果
  中的类型参数必须显式提供（`Zero[int]()`）。

**常见错误**

- 改用 `interface{}`（或 `any`）作为参数类型。对于这个简单的函数体它能编译，
  但值到达时类型已被擦除 —— 不能对它做算术、比较，也不能在无需类型断言的
  情况下以自身类型返回它。类型参数保留了类型。

**关键细节：**`any` 作为**约束**和 `any` 作为**类型**是同一个词的不同职责。
作为约束时它表示“没有限制”；一旦函数体需要某个运算符，约束就必须收窄为支持
该运算符的类型集 —— 见 generics2。

**另见：**generics2（约束）· generics3（泛型类型）·
interfaces3（`any` 替代方案）· [本章](../README.md)

**参考资料**

- Go 博客 — 泛型简介：https://go.dev/blog/intro-generics
- Go 规范 — 类型参数声明：https://go.dev/ref/spec#Type_parameter_declarations
