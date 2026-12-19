# 综合应用

这两个练习不再只演练单个特性，而是像真实代码那样把多个特性组合起来。
实现一个标准库定义的接口，以及用映射、互斥锁、方法和哨兵错误构建一个
小型并发安全类型。

## 1. 实现 `sort.Interface`

```go
type ByAge []Person

func (a ByAge) Len() int           { return len(a) }
func (a ByAge) Less(i, j int) bool { return a[i].Age < a[j].Age }
func (a ByAge) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }

sort.Sort(ByAge(people))
```

`applied1`。在**已定义切片类型**上实现三个方法，`sort.Sort` 就能对它
排序——`methods` 章节（非结构体类型上的方法）、`interfaces` 章节
（隐式满足）和 `type_aliases` 章节（已定义类型）在这里同时用到。

接收者是值而不是指针，`Swap` 依然有效：`a` 是切片，所以副本共享同一个
底层数组。这就是 `pointers` 章节中"复制的头部，共享的数据"规则在发挥
作用。

`Less` 必须是**严格弱序**——`Less(i, i)` 为假，并且在不同元素之间保持
一致。像 `a[i].Age <= a[j].Age` 这样的比较违反了它，可能让排序行为
异常，而不只是顺序古怪。

值得了解的是这个 API 周边发生的变化：现代 Go 通常写成

```go
slices.SortFunc(people, func(a, b Person) int { return cmp.Compare(a.Age, b.Age) })
```

它不需要类型声明，而且更快（每次比较没有接口分派）。`sort.Interface`
仍然重要，因为你会经常读到它，而且它是拥有多个方法接口最清晰的小例子。
注意约定是反过来的：`sort.Interface` 需要 `bool` 类型的"小于"，
`slices.SortFunc` 需要三路比较的 `int`。

## 2. 并发安全的存储

```go
var ErrNotFound = errors.New("key not found")

type Store struct {
    mu sync.Mutex
    m  map[string]int
}

func NewStore() *Store { return &Store{m: make(map[string]int)} }

func (s *Store) Set(key string, val int) {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.m[key] = val
}

func (s *Store) Get(key string) (int, error) {
    s.mu.Lock()
    defer s.mu.Unlock()
    v, ok := s.m[key]
    if !ok {
        return 0, ErrNotFound
    }
    return v, nil
}
```

`applied2`。二十行里有六个想法：

- **互斥锁紧挨着它所保护的数据**，作为第一个字段，两个方法都会获取它
  （`sync`）。
- **指针接收者**，因为值接收者会复制互斥锁——而被复制的锁保护不了
  任何东西（`methods`）。
- **存在 `NewStore`**，因为零值不可用：`nil` 映射写入时会 panic
  （`maps`）。
- **映射是未导出的**，因此无法绕过锁。这正是该类型存在的全部理由，
  而不是到处传递裸映射（`structs`）。
- **逗号-ok 区分不存在与零值**——没有它，存储的 `0` 和缺失的键给出
  相同答案（`maps3`）。
- **哨兵错误**让调用方可以写 `errors.Is(err, ErrNotFound)` 而不是
  比较字符串（`errors2`）。

这种设计可以推广：这就是 Go 中每个缓存、注册表和内存索引的形态。
扩大规模时，接下来的决策是在读占主导时改用 `RWMutex`（`safety1`）、
当单个锁成为瓶颈时分片，以及一旦任何操作可能阻塞就在方法上加入
`context`。

```ascii
Store（导出类型，未导出映射）
   │
   ├─ mu  保护 ──┐
   └─ m  map[K]V ◄──┘
        ▲
   Set / Get  —— 唯一的入口；无法跳过锁
```

## 3. 实践中的"综合应用"意味着什么

两个练习共享一种值得命名的形态：**拥有自身不变式的小类型**。
`ByAge` 拥有它的排序规则；`Store` 拥有它的加锁规则。调用方无法用错，
因为不存在绕过方法的入口。

这就是整个中级部分的收获——未导出字段、方法、接口和哨兵错误之所以
存在，就是为了让正确性集中在一个地方，而不是成为每个调用方的责任。

## 常见陷阱

- **持有互斥锁的类型使用值接收者会复制锁。** 始终使用指针接收者。
- **`Less` 必须是严格的**（用 `<`，不用 `<=`）。
- **`sort.Sort` 不是稳定的**；`sort.SliceStable` / `slices.SortStableFunc`
  才是。
- **`nil` 映射写入时会 panic**——所以要提供构造函数。
- **从 getter 返回内部映射**会泄漏锁所保护的东西。
- **在 `Lock()` 之后立即写 `defer mu.Unlock()`**，这样每条返回路径都会
  解锁。
- **用 `-race` 运行它**——未加锁的路径在暴露之前是看不见的。

## 练习列表

- **applied1** —— 实现 `Less` 和 `Swap`，让 `sort.Sort` 能按年龄排序。
- **applied2** —— 在互斥锁保护的存储上实现 `Set`，其 `Get` 返回哨兵错误。

## 来源参考

- [pkg.go.dev：sort.Interface](https://pkg.go.dev/sort#Interface) ·
  [slices.SortFunc](https://pkg.go.dev/slices#SortFunc) ·
  [cmp.Compare](https://pkg.go.dev/cmp#Compare)
- [pkg.go.dev：sync.Mutex](https://pkg.go.dev/sync#Mutex) ·
  [errors.Is](https://pkg.go.dev/errors#Is)
- [Effective Go：接口与方法](https://go.dev/doc/effective_go#interfaces_and_types)
- [数据竞争检测器](https://go.dev/doc/articles/race_detector)

**下一章：[capstone](../capstone/) →** —— 同样的综合应用，分八个阶段，
组成一个运行中的服务。
