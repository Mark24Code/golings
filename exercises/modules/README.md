# 模块与包

到目前为止的每一章都默默生活在同一个模块里：本仓库根目录下的 `go.mod`。
本章把这套机制显式地展示出来。**包**（package）是一起编译的 `.go` 文件
所在的目录；**模块**（module）是以一个单元进行版本管理和发布的包树，
由根目录下的 `go.mod` 描述。

这些练习离线运行（`GOPROXY=off`），所以这里的所有依赖都是本地目录。模块
系统中需要网络的部分——下载、校验和、跨注册中心的版本选择——会在文末以
文字说明。

## 1. `go.mod` 为模块命名

```go
module example.com/hello     // 模块路径

go 1.26.0                    // 语言版本（第 6 节）
```

`go mod init example.com/hello` 会写出这个文件。**模块路径**既是模块的
名字，也是其内部每个包的导入前缀。没有 `module` 行，工具链无法定位任何
东西（`modules1`）：

```
go: error reading go.mod: missing module declaration
```

在有人尝试下载之前，这个路径不必解析到真实服务器。对于你会发布的模块，
请使用仓库 URL（`github.com/you/project`）；对于永远不会发布的模块，任何
形似域名的名字都可以，而 `example.com` 正是为此保留的。

## 2. 导入路径 = 模块路径 + 目录

```ascii
module example.com/shop          go.mod
         │
         ├── shop.go             import "example.com/shop"
         └── cart/cart.go        import "example.com/shop/cart"
                                         └─ 模块 ─┘└ 目录 ┘
```

`modules2`。包的导入路径从来不只是它的目录名——`import "cart"` 会让
工具链去标准库里找，什么也找不到，然后报错 `package cart is not in std`。
只有标准库才有短路径。

**包名**（`package` 子句）与路径是分开的。按照惯例，它与路径的最后一段
相同，并且你正是在调用处输入它：`cart.Total`。一个目录恰好容纳一个包，
外加一个可选的外部 `_test` 包（见下一节）。

## 3. 导出意味着首字母大写

```go
type Reading struct {
    Celsius float64     // 对导入者可见
    raw     []byte      // 仅在 temp 包内可见
}

func Fahrenheit(r Reading) float64 { … }   // 已导出
func round(x float64) float64 { … }        // 未导出
```

`modules3`。Go 没有 `public`/`private` 关键字：以大写字母开头的标识符会
从其包中**导出**，其他的一律不导出。该规则同样适用于类型、函数、常量、
变量、结构体字段和方法——而且它是按**包**划分的，不是按文件或模块。

位于 `package temp_test`（一个**外部测试包**，同一目录，带 `_test` 后缀）
中的测试像其他任何客户端一样导入 `temp`，只能看到其导出的 API。位于
`package temp` 中的测试则能看到一切。如果你想让测试证明该 API 可以从
外部使用，就采用外部形式。

## 4. `internal/` 限制谁可以导入

```ascii
example.com/bank
├── report.go                    ✗ 不能导入 ledger/internal/money
└── ledger/
    ├── ledger.go                ✓ 可以导入 ledger/internal/money
    └── internal/money/
```

`modules4`。路径中包含 `internal` 元素的包，只能被以该 `internal` 目录
的**父目录**为根的代码导入。其中导出的名字只对该子树导出，对其他任何地方
都不导出；编译器会强制执行这一点：

```
use of internal package example.com/bank/ledger/internal/money not allowed
```

这正是模块把辅助代码挡在公共 API 之外的方式：`internal/` 下的代码可以
自由修改，因为其他模块无法依赖它。遇到被阻止的导入时，解决办法几乎总是
改走那个拥有该 internal 包的公共包。

## 5. `require` 与 `replace`

```go
module example.com/app

go 1.26.0

require example.com/mathx v0.0.0

replace example.com/mathx => ./mathx
```

`modules5`。`require` 说明本模块依赖哪些模块，以及最低版本是多少。
`replace` 说明从哪里获取某个模块以代替常规下载——这里是一个拥有自己
`go.mod` 的同级目录。使用目录替换时，`require` 行上的版本只是一个占位符；
它必须在语法上合法，但不会拉取任何东西。

`replace` **只在主模块**（也就是你正在构建的那个模块）中生效。依赖的
`go.mod` 中的 `replace` 会被忽略，所以它是开发工具，而不是可以交付给用户
的东西。

## 6. 主版本号位于导入路径中

```go
require example.com/units/v2 v2.0.0

import "example.com/units/v2"     // 路径以 /v2 结尾……
units.CToF(20)                    // ……包名仍然是 units
```

`modules6`。Go 的**导入兼容性规则**：如果一个旧包和一个新包拥有相同的
导入路径，新包必须向后兼容旧包。因此破坏性变更（v2、v3……）会获得一个
带 `/vN` 后缀的**新路径**，模块自己的 `go.mod` 也会声明
`module example.com/units/v2`。`v0` 和 `v1` 没有后缀。

值得了解的后果：同一模块的 `v1` 和 `v2` 是不同的模块，可以在一次构建中
并排导入；而忘记后缀会得到
`no required module provides package example.com/units`，因为
`example.com/units`（v1）从未被 require。

## 7. `go` 行是语言版本

```go
go 1.21     // for i := range n  →  需要 go1.22 或更高版本
```

`modules7`。`go` 指令不是关于你碰巧装了哪个工具链的注释。它设定了模块
代码编译时使用的**语言版本**，并且从 Go 1.21 起它还是一个最低要求：更旧
的工具链会拒绝构建该模块。语言变更也受它控制——声明 `go 1.21` 的模块
不能对整数进行 range，并且保留 1.22 之前的共享循环变量，即使它是由 Go
1.26 编译的。

构建中的每个模块都按自己的 `go` 版本编译，这正是语言变化时旧依赖还能
继续工作的原因。

## 8. `init` 与空白导入

```go
// package email
func init() {
    sender.Register("email", send)
}

// package notify
import _ "example.com/notify/sender/email"   // 把它链接进来，运行它的 init
```

`modules8`。每个包都可以定义 `init()` 函数。它们不接受参数，不能被调用，
只会自动运行一次，在包的变量初始化之后、且它导入的每个包都完成自己的
init 之后运行。顺序由导入图固定，所以 `init` 可以依赖其依赖项已经就绪。

但只有包**在程序中**时 `init` 才会运行，而只有当某处导入了一个包时，它
才在程序中。Go 拒绝未使用的导入，于是有了**空白导入** `_`：纯粹为了副作用
而导入一个包。这就是 `database/sql` 驱动模式：

```go
import (
    "database/sql"
    _ "github.com/lib/pq"     // 注册 "postgres" 驱动
)

db, err := sql.Open("postgres", dsn)
```

让 `init` 保持小巧、副作用少：它在 `main` 之前运行，无法返回错误，而且在
测试中也会运行。

## 9. 工作区：`go.work`

```go
go 1.26.0

use (
    ./app
    ./greet
)
```

`modules9`。**工作区**（workspace）让你同时开发多个模块。`use` 中列出的
每个模块都是主模块，它们之间的导入会解析到本地目录——不需要 `replace`
行，也不需要修改任何 `go.mod`。`go work init` 创建该文件，
`go work use ./dir` 向其中添加模块。

与 `replace` 的区别：`go.work` 位于模块之外，因此每个 `go.mod` 都保持它
发布时的原样。`go.work` 描述的是某位开发者的检出布局，通常不提交。工具链
从当前目录向上查找来找到它；`GOWORK=off` 会忽略它。

## 10. `go mod tidy` 与 `// indirect`

```go
require example.com/table v0.0.0

require example.com/pad v0.0.0 // indirect
```

`modules10`。`go mod tidy` 会重写 `go.mod`（以及 `go.sum`），使其与代码
中实际的导入相匹配：补上缺失的，移除无人导入的要求，并用 `// indirect`
标记那些仅因某个依赖需要你才需要的模块。从 Go 1.17 起，主模块的 `go.mod`
会列出构建中提供某个包的每个模块，包括间接模块，这样工具链无需读取每个
依赖的 `go.mod` 就能加载模块图。缺少其中一个会中止构建：

```
go: updates to go.mod needed; to update it:
	go mod tidy
```

`go mod tidy -diff`（Go 1.23）会打印 tidy 将做的改动，如果有任何改动则以
非零状态退出，且不写入文件——适合放进 CI 的形式。

## 11. Vendoring（依赖本地化）

```
go mod vendor      # 把每个需要的包复制到 ./vendor
```

`modules11`。`vendor/` 保存每个依赖包的副本，外加 `vendor/modules.txt`，
记录它们来自哪些模块版本。当存在 `vendor/` 目录且 `go` 行为 1.14 或更高
时，构建默认从它读取（`-mod=vendor`），绝不触碰模块缓存或网络。

`go.mod` 和 `modules.txt` 必须一致。改动了依赖要求却没有重新运行
`go mod vendor`，每次构建都会停止：

```
go: inconsistent vendoring in …:
	example.com/slug@v0.0.0: is explicitly required in go.mod, but not marked as explicit in vendor/modules.txt
```

Vendoring 用仓库体积换取除源码树外别无所需的构建。大多数项目改用模块代理
和 `go.sum`。

## 工具链如何找到一个包

```mermaid
flowchart TD
  I["导入路径"] --> S{"标准库？"}
  S -- 是 --> G["GOROOT/src"]
  S -- 否 --> M{"在主模块内？<br/>(go.mod 或 go.work use)"}
  M -- 是 --> L["该模块的目录"]
  M -- 否 --> R{"replace 到目录？"}
  R -- 是 --> D["该目录"]
  R -- 否 --> V{"使用 vendor/？"}
  V -- 是 --> VD["vendor/"]
  V -- 否 --> C["模块缓存<br/>(GOPROXY 下载，go.sum 校验)"]
```

本章的每个练习都停留在这张图的前四个方框中。最后一个方框是下一节的主题。

## 本章未涉及：网络部分

这些内容需要模块代理、校验和数据库或已发布的版本，而这些练习以
`GOPROXY=off` 运行。它们是你第一次遇到项目依赖他人代码时会碰到的东西。

- **`go get example.com/mod@v1.4.2`** —— 添加或修改 `go.mod` 中的依赖
  要求。`@latest` 选择最新的发布版本；`@none` 移除该依赖。从 Go 1.17 起，
  `go get` 只管理 `go.mod`；安装二进制文件要用
  `go install example.com/cmd@version`。
- **`go.sum` 与校验和数据库** —— `go.sum` 记录构建使用的每个模块版本
  （及其 `go.mod`）的加密哈希，工具链会据此校验每次下载。第一次见到某个
  版本时，其哈希会对照 `sum.golang.org`（`GOSUMDB`，一个公开的、只追加的
  日志）进行检查，因此代理或源服务器无法交给你与他人不同的代码。提交
  `go.sum`。目录替换不会被哈希，这就是这里没有练习使用它的原因。
- **最小版本选择（MVS）** —— 每条 `require` 都是一个*最低要求*。对于每个
  模块，构建采用图中任何人要求的最高下限——绝不会仅仅因为存在更新版本就
  采用它。结果仅凭 `go.mod` 即可复现，无需单独的锁文件，且只有在你要求时
  （`go get -u`）才会升级。
- **`GOPROXY`、`GOPRIVATE`、`GONOSUMDB`** —— `GOPROXY` 列出模块从哪里
  下载（默认 `https://proxy.golang.org,direct`；`off` 禁止下载，正如这里）。
  `GOPRIVATE` 是一个模块路径的 glob 列表，例如 `github.com/yourcorp/*`，
  这些路径会同时跳过公共代理和校验和数据库，于是私有代码被直接拉取，其
  路径也不会泄露。`GONOPROXY` 和 `GONOSUMDB` 分别设置这两半。
- **`toolchain` 与 `GOTOOLCHAIN`** —— 从 Go 1.21 起，`go.mod` 可以写
  `toolchain go1.26.4` 来推荐某个特定发行版。在默认的 `GOTOOLCHAIN=auto`
  下，比模块的 `go` 或 `toolchain` 行更旧的 `go` 命令会下载更新的工具链并
  重新运行自己。`GOTOOLCHAIN=local` 禁止这样做，并直接失败。
- **`retract`** —— 模块作者通过发布一个更新的版本来撤回坏版本，其
  `go.mod` 写着 `retract v1.2.0 // data race in Parse`。之后 `go get` 在
  解析 `@latest` 时会跳过被撤回的版本，而 `go list -m -u` 会警告已经依赖
  它的用户。它从不删除任何东西：已发布的版本是不可变的。

## 常见陷阱

- **`import "cart"` 是在查标准库。** 非标准库导入总是以模块路径开头。
- **小写在任何地方都未导出**，包括结构体字段——这也是 `encoding/json`
  看不到它们的原因。
- **`internal/` 关乎导入路径，而非模块。** 即使是同一模块中的另一个包，
  只要位于 internal 的父目录之外，也会被阻止。
- **依赖中的 `replace` 不起作用。** 只有主模块的 `replace` 行才算数。
- **`/v2` 放在导入路径里，而不是包名里。** 你仍然调用 `units.CToF`。
- **`go` 行会改变语义**，而不仅仅是哪些特性可以编译——循环变量的作用域
  也在其中。
- **未使用的导入是错误；空白导入不是。** 为了副作用而导入的包如果不带
  `_`，会编译失败。
- **不要手动把 `go.mod` 改得整齐。** `go mod tidy` 知道完整的导入图；你
  不知道。
- **在 vendored 模块中，每次修改 `go.mod` 后都要重新运行
  `go mod vendor`。**

## 练习列表

- **modules1** —— 给 `go.mod` 填上测试导入的模块路径。
- **modules2** —— 用完整路径导入同一模块中的包。
- **modules3** —— 导出外部测试包所需的内容。
- **modules4** —— 通过拥有该包的 API 访问 `internal` 包。
- **modules5** —— require 一个同级模块，并把构建指向它的目录。
- **modules6** —— 通过主版本路径导入 v2 模块。
- **modules7** —— 把 `go` 行提升到代码所写的版本。
- **modules8** —— 仅仅为了 `init` 而引入一个包。
- **modules9** —— 向工作区添加一个本地模块。
- **modules10** —— 让工具链把偏离的 `go.mod` 调回正轨。
- **modules11** —— 让 `vendor/` 与 `go.mod` 重新同步。

## 来源参考

- [Go Modules Reference](https://go.dev/ref/mod) —— 完整规范；
  参见[主版本后缀](https://go.dev/ref/mod#major-version-suffixes)、
  [`replace`](https://go.dev/ref/mod#go-mod-file-replace)、
  [`go`](https://go.dev/ref/mod#go-mod-file-go)、
  [工作区](https://go.dev/ref/mod#workspaces)、
  [`go mod tidy`](https://go.dev/ref/mod#go-mod-tidy)、
  [vendoring](https://go.dev/ref/mod#vendoring)
- 网络部分：[MVS](https://go.dev/ref/mod#minimal-version-selection) ·
  [校验和数据库](https://go.dev/ref/mod#checksum-database) ·
  [私有模块](https://go.dev/ref/mod#private-modules) ·
  [`retract`](https://go.dev/ref/mod#go-mod-file-retract) ·
  [`toolchain`](https://go.dev/ref/mod#go-mod-file-toolchain) ·
  [Go Toolchains](https://go.dev/doc/toolchain)
- [go.mod 文件参考](https://go.dev/doc/modules/gomod-ref) ·
  [管理依赖](https://go.dev/doc/modules/managing-dependencies) ·
  [组织 Go 模块](https://go.dev/doc/modules/layout)
- [教程：创建一个 Go 模块](https://go.dev/doc/tutorial/create-module) ·
  [教程：多模块工作区](https://go.dev/doc/tutorial/workspaces)
- [Go 博客：使用 Go Modules](https://go.dev/blog/using-go-modules) ·
  [Go Modules：v2 及以后](https://go.dev/blog/v2-go-modules) ·
  [模块镜像与校验和数据库上线](https://go.dev/blog/module-mirror-launch)
- [`go` 命令：内部包](https://pkg.go.dev/cmd/go#hdr-Internal_packages) ·
  [规范：导出标识符](https://go.dev/ref/spec#Exported_identifiers) ·
  [包初始化](https://go.dev/ref/spec#Package_initialization)
- [Effective Go：init 函数](https://go.dev/doc/effective_go#init) ·
  [pkg.go.dev：database/sql](https://pkg.go.dev/database/sql)

**下一章：[dependency_injection](../dependency_injection/) →** —— 有了包之后，
如何把一个包的行为传入另一个包，以便对它进行测试。
