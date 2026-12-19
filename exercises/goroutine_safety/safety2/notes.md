## safety2 — sync.Map

```go
func (r *Registry) Set(name string, id int) { r.m.Store(name, id) }
func (r *Registry) Get(name string) (int, bool) {
    v, ok := r.m.Load(name)
    if !ok { return 0, false }
    return v.(int), true
}
```

**为什么可行**

- 普通 `map` 不适合并发写入。`sync.Map` 的 `Store`/`Load` 可以安全地同时使用，
  所以许多 goroutine 可以同时填充注册表。

**底层原理**

- 对普通映射的并发写入不只是把它弄坏——运行时检测到这种情况并以
  `fatal error: concurrent map writes` 中止进程。这不是 panic，`recover` 也无法
  捕获：一次映射写入跨越桶、计数和扩容状态，运行时不接受从一个半更新的映射
  继续下去。`sync.Map` 用一套为并发而建的实现避免了这种中止——历史上是无锁读
  映射加背后一把由互斥锁保护的脏映射，从 Go 1.24 起则是并发哈希前缀树。

**常见错误**

- 把 `sync.Map` 当作默认的并发映射。它存储 `any`，所以你失去类型安全、要付出
  装箱的内存分配、得不到 `len`，而且 `Range` 只看到一份快照。用 `RWMutex`
  保护的 `map[K]V`（safety1）通常更清晰也更快。

**关键细节：** 只在它自己的文档点名的两种场景下使用它——键只写一次而读很多次，
或者互不相交的 goroutine 访问互不相交的键（缓存、注册表）。`Load` 返回
`(any, bool)`，所以错误的类型断言会在*读取*点 panic，离造成它的 `Store`
很远。

**另见：** safety1（`RWMutex` + map）· sync1（它所替代的锁）·
maps1（普通映射上的逗号-ok）· [safety 章节](../README.md)

**参考资料**

- pkg.go.dev — sync.Map: https://pkg.go.dev/sync#Map
- Go 1.24 发行说明 — 哈希前缀树重写: https://go.dev/doc/go1.24#sync
- src/sync/map.go: https://github.com/golang/go/blob/master/src/sync/map.go
