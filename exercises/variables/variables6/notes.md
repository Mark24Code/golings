## variables6 — 常量不能被重新赋值

```go
var x = 10 // 原为：const x = 10
func main() {
    fmt.Println(x)
    x = x + 1 // 现在合法 —— x 是变量
    fmt.Println(x)
}
```

**为什么可行**

- 代码用 `x = x + 1` 重新赋值 `x`。`const` 是不可变的，因此那一行无法编译。
  把声明改为 `var` 后 `x` 就变为可变的。

**底层原理**

- 根本没有可以赋值*给*的对象：常量没有存储位置，只有一个在名字出现处被编译器
  粘贴进去的值。因此这不是可以绕过的权限检查 —— 目标根本不存在。

**常见错误**

- 把 `const` 当作“安全的默认选择”，后来却发现值需要改变。这是关于绑定的
  选择，而非谨慎与否：只要你会重新赋值的值，就是 `var`，没有例外。

**关键细节：**包级 `var` 在 `main` 运行之前按依赖顺序初始化，随后运行任何
`init()` 函数 —— 因此 `var` 可以从其他包状态计算得出，而 `const` 不能。

**另见：**variables5（常量需要值）· variables1（声明形式）·
[本章](../README.md)

**参考资料**

- Go 规范 — 常量声明：https://go.dev/ref/spec#Constant_declarations
- Go 规范 — 包初始化：https://go.dev/ref/spec#Package_initialization
