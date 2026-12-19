## errors3 — 自定义错误类型与 errors.As

```go
type ValidationError struct{ Field string }

func (e *ValidationError) Error() string {
    return fmt.Sprintf("invalid field %q", e.Field)
}

var ve *ValidationError
if errors.As(err, &ve) {
    use(ve.Field) // 数据在包装后仍然保留
}
```

**为什么可行**

- 任何带有 `Error() string` 方法的类型都是 `error`，所以结构体可以携带结构化
  的细节——这里是出错的字段。`errors.As` 遍历包装链，寻找可赋值给你传入的
  指针的东西，并将其赋值。

**底层原理**

- 该方法声明在 `*ValidationError` 上，所以满足 `error` 的是**指针**——值接收
  者会让 `T` 和 `*T` 都满足，而指针接收者只有 `*T`。这就是代码返回
  `&ValidationError{…}` 并匹配到 `*ValidationError` 的原因。

**常见错误**

- 传给 `errors.As` 的东西不对。它需要**指向**目标变量的指针：
  `errors.As(err, &ve)`，而不是 `errors.As(err, ve)`。传入非指针会 panic。

**关键细节：** 哨兵还是类型？哨兵（`errors2`）回答发生了*哪一种*失败；
自定义类型回答*携带了什么数据*。当调用者需要某个字段时——重试等待时长、
无效字段、HTTP 状态码——就使用类型。

**另见：** errors2（哨兵）· interfaces3（type switch）·
methods1（方法集）· errors5 · [本章](../README.md)

**参考资料**

- pkg.go.dev — errors.As: https://pkg.go.dev/errors#As
- Go blog — Working with Errors in Go 1.13: https://go.dev/blog/go1.13-errors
