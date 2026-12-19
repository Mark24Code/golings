# golings

[![CI](https://github.com/madhank93/golings/actions/workflows/ci.yml/badge.svg)](https://github.com/madhank93/golings/actions/workflows/ci.yml)
[![Docs](https://github.com/madhank93/golings/actions/workflows/pages.yml/badge.svg)](https://golings.madhan.app)

![gopher](misc/gopher-dance.gif)

> rustlings，但面向 Go。

用 [rustlings](https://github.com/rust-lang/rustlings) 的方式学习 Go：**刻意为
之的小型残缺练习**，从变量到并发逐个修复，内容涵盖到 Go 1.26。交互式终端 UI 会
在你每次保存时重新运行练习，只有当测试通过**并且** `golangci-lint` 没有问题时
才允许你继续前进。

📖 **文档与完整课程：<https://golings.madhan.app>**

> 这是原始 [mauricioabreu 的 golings](https://github.com/mauricioabreu/golings)
> 的维护版分支，基于 [mise](https://mise.jdx.dev/) 工具链、Bubble Tea TUI、
> 扩充后的课程以及文档站重新构建。

## 快速开始

本项目使用 [mise](https://mise.jdx.dev/) 固定工具链（Go 1.26、gopls、
golangci-lint）——你不需要在全局安装 Go。

```sh
brew install mise        # macOS；其他平台请参阅 mise 文档
git clone https://github.com/madhank93/golings
cd golings
mise install             # 安装 Go、gopls、golangci-lint
mise run watch           # 构建并启动交互式 TUI
```

就这么简单。TUI 会高亮下一个未完成的练习——打开对应文件，让它编译通过 / 通过测试，
移除 `// I AM NOT DONE` 标记，然后保存。

### GitHub Codespaces

在 Codespace（或 VS Code **开发容器**）中打开仓库。devcontainer 会安装 mise 并准备
好相同的固定工具链，然后运行 `mise run watch` 即可。

## 完成练习

练习位于 `exercises/<topic>/`。每个主题都有一个 README，里面包含相关资源——
开始之前请先读一读。

在 watch TUI 中：

| 按键 | 操作 |
| --- | --- |
| `↑` / `↓`（或 `k` / `j`） | 在练习之间移动 |
| `⏎` | 运行选中的练习 |
| `e` | 在 `$VISUAL` / `$EDITOR` 中打开练习（找不到时回退到 `vi`） |
| `h` | 显示下一条提示（提示 → 更强的提示 → 答案），再按一次隐藏 |
| `r` | 将练习重置为初始状态 |
| `n` | 跳到下一个未完成的练习 |
| `/` | 按名称或主题搜索练习（`⏎` 运行匹配项，`Esc` 取消） |
| `q` | 退出 |

## 常用命令

```sh
mise run watch           # 交互式监视循环（主要命令）
mise run watch -e modules1   # …直接从指定的练习打开
mise run list            # 列出所有练习及其你的进度
mise run update          # 拉取最新改动且不丢失你的进度
mise run test            # 测试工具本身（-race）
mise run lint            # 对工具源码运行 lint
mise run site            # 在本地运行文档站
```

`mise run update` 会暂存你正在编辑的内容，拉取更新，然后再恢复它们。你的完成记录
（`.golings-state.json`）未被跟踪，因此你的完成数量和连续打卡天数在每次更新后都会
保留。

## 卡住时怎么办

帮助是分级递进的，让你只取自己需要的部分：每个文件中的 `// FIXME` 注释会提示你
*该做什么*；在 watch 模式下，`h` 会逐次显示分级提示，从错误的含义到需要修改的位置，
最后才是答案；`./bin/golings hint <name>` 会直接跳到答案；而
[`solution`](https://github.com/madhank93/golings/tree/solution) 分支包含每道练习
的完整参考答案——例如 `git show solution:exercises/variables/variables1/main.go`。
在偷看答案之前，先试试前两种方式。

## 编辑器配置（VS Code）

仓库自带 `.vscode/` 配置。打开时，VS Code 会提示你安装推荐的 **Go** 和 **mise**
扩展——两个都接受并重新加载。该配置让 Go 扩展直接使用 mise 提供的 `go`/`gopls`，
因此即使 VS Code 不是在 mise shell 中启动的，代码补全、悬停提示、转到定义、
保存时格式化和 `golangci-lint` 也都能正常工作。（如果什么都不起作用，等 Go 扩展
安装完工具后重新加载窗口。）

注意：未解决的练习是**故意损坏的**，因此无法编译——在把它修到能编译之前，gopls
无法在文件内提供补全或转到定义。这是预期行为；随着代码逐渐合法，IntelliSense
就会开始工作。

## 参与贡献

参见 [CONTRIBUTING.md](./CONTRIBUTING.md)。

## 学习资源

* [A Tour of Go](https://go.dev/tour/)
* [Go by Example](https://gobyexample.com)
* [Effective Go](https://go.dev/doc/effective_go)

## 其他 'lings

* [rustlings](https://github.com/rust-lang/rustlings)
* [ziglings](https://github.com/ratfactor/ziglings)

## 致谢

* 原始 [golings](https://github.com/mauricioabreu/golings) 由 Maurício Antunes 创作。
* Gopher 美术素材由 [@egonelbre](https://github.com/egonelbre/gophers)（CC0）提供，
  Go gopher 由 Renée French 创作。
