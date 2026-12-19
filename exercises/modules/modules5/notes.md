## modules5 — require + replace 本地模块

```text
// go.mod
module example.com/app

go 1.26.0

require example.com/mathx v0.0.0

replace example.com/mathx => ./mathx
```

**为什么可行**

- `require` 表示构建依赖模块 `example.com/mathx`；`replace` 说明它的源码
  在哪里。当右侧是一个目录时，go 命令会读取 `./mathx/go.mod` 及其旁边的
  包，而不是下载任何东西。

**底层原理**

- 每个被导入的包都必须由依赖图中的某个模块提供，所以单有 `replace` 是
  不够的——没有 `require`，构建会失败并报
  `no required module provides package example.com/mathx`。`require` 中的
  版本是一个占位符：目录替换没有版本，而 `v0.0.0` 是习惯上的占位写法。

**常见错误**

- 把 `replace` 指向一个 `go.mod` 声明了不同路径的目录。目标必须是一个
  模块（它需要自己的 `go.mod`），并且它的 `module` 行必须与被替换的路径
  一致，否则构建会中止并报
  `module declares its path as ... but was required as ...`。

**关键细节：** `replace` 只在**主模块的** `go.mod` 中生效——也就是你运行
go 命令的那个模块。依赖中的 replace 会被忽略，所以依赖本地 `replace` 的
模块无法被他人直接使用；它是开发工具，不是发布机制。

**另见：** modules1（go.mod） · modules2（导入路径） · [本章](../README.md)

**参考资料**

- Go Modules Reference — require 指令：https://go.dev/ref/mod#go-mod-file-require
- Go Modules Reference — replace 指令：https://go.dev/ref/mod#go-mod-file-replace
- 管理依赖 — 在本地目录中 require 模块代码：https://go.dev/doc/modules/managing-dependencies#local_directory
