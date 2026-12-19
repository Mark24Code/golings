## maps1 — 映射类型要写明两部分

```go
m := make(map[string]int)
m["John"] = 30
m["Ana"] = 21
fmt.Printf("John is %d and Ana is %d", m["John"], m["Ana"])
```

**为什么可行**

- 单独的 `map` 不是类型：它需要键类型和值类型，即 `map[string]int`。
  `make` 随后分配哈希表，而 `m[k] = v` 负责插入。

**底层原理**

- 映射值是一个**指向运行时哈希表的指针**，所以把映射传给函数会共享
  它——在函数内部做的插入和删除对调用方可见，这与向切片追加不同。
  零值是 `nil`：可读，但写入会以 `assignment to entry in nil map`
  触发 panic。

**常见错误**

- 写了 `var m map[string]int` 之后又执行 `m["k"] = 1`。声明得到的是
  `nil` 映射；`make` 或字面量才能得到可用的映射。

**关键细节：** 键类型必须是**可比较**的——字符串、数字、布尔值、
指针，以及由可比较字段组成的结构体或数组。切片、映射和函数不能
作为键，因为没有为它们定义 `==`。

**另见：** maps2（字面量） · maps3（缺失键） · safety2（并发映射） ·
[本章](../README.md)

**参考资料**

- Go 规范 —— 映射类型：https://go.dev/ref/spec#Map_types
- Go 博客 —— Go 映射实战：https://go.dev/blog/maps
