## pprof2 — 用 MemStats 测量驻留

```go
runtime.GC()
runtime.ReadMemStats(&before)
keep := alloc()
runtime.GC()
runtime.ReadMemStats(&after)
runtime.KeepAlive(keep)

return int64(after.HeapAlloc) - int64(before.HeapAlloc)
```

**为什么可行**

- `HeapAlloc` 是存活的堆字节数。在前后各做一次强制 GC 后读取它，
  得到的是该分配**驻留**的字节数 —— 而不是它反复分配又释放的字节数。

**底层原理**

- 这两个额外的调用都不可或缺。没有 `runtime.GC()`，读数会包含尚未回收的
  垃圾，因此你测量的是分配速率而不是驻留量。没有 `runtime.KeepAlive(keep)`，
  编译器可能把该值在第二次读取之前视为已死亡并报告零 —— 尽管该值在源码中
  仍在作用域内，但作用域并不是保持对象存活的东西。

**常见错误**

- 在请求路径中调用 `ReadMemStats`。它**会停止整个世界**以获得一致的
  快照；它是诊断工具，不是用来持续采样的指标。

**关键细节：** 有用的字段有 `HeapAlloc`（当前存活）、`TotalAlloc`
（累计，从不减少）、`Sys`（来自操作系统）、`NumGC` 和 `PauseTotalNs`。
如果要看**分配位置**而不是总量，请使用堆 profile：
`go test -memprofile mem.out`，然后比较 `-alloc_space` 与 `-inuse_space`。

**uint64 回绕风险：** `HeapAlloc` 是 `uint64`，所以在堆*收缩*时
`after - before` 会回绕成接近 2⁶⁴ 的数，而不是变成负数。天真的
`if got < want` 检查就会在一个毫无意义的测量上通过。先把两边都转换成
`int64`，这样堆收缩时读出的就是负的差值。

**为什么要用容差范围、而不是精确计数：** 结果是*净*堆差值。
第二次 `runtime.GC()` 也会释放第一次快照时仍然存活的垃圾，所以测得的
增长会比真实分配大小低几 KB —— 1 MiB 的切片通常报告 ~1008–1043 KB。
对 MemStats 做精确到字节的断言天生就不稳定；应当断言一个范围。

**另见：** pprof1（CPU）· pprof3 · unsafe1（结构体大小）· testadv4 ·
[本章](../README.md)

**参考资料**

- pkg.go.dev — runtime.MemStats: https://pkg.go.dev/runtime#MemStats ·
  runtime.KeepAlive: https://pkg.go.dev/runtime#KeepAlive
- Go — 诊断: https://go.dev/doc/diagnostics
