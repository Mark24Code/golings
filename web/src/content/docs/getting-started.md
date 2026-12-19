---
title: 入门指南
description: 安装 golings 并开始使用交互式练习运行器。
---

## 前置条件

golings 使用 [mise](https://mise.jdx.dev/) 固定工具链（Go 1.26）和
linter，因此你不需要在全局安装 Go。

```sh
brew install mise        # macOS；其他平台请参阅 mise 文档
```

## 安装配置

```sh
git clone https://github.com/madhank93/golings
cd golings
mise install             # 安装 Go 1.26、gopls、golangci-lint
mise run watch           # 启动交互式 TUI
```

## 在 GitHub Codespaces 中使用

更喜欢零配置的云端环境？在 [devcontainer](https://containers.dev/) 中打开仓库
（GitHub Codespaces 或 VS Code 的 **Dev Containers** 扩展）。它会安装 **mise**，
并准备好与本地完全相同的固定工具链——Go 1.26、gopls、golangci-lint——然后构建
二进制文件。容器就绪后，只需运行：

```sh
mise run watch
```

集成终端中的 `PATH` 里已经包含 `go`、`gopls` 和 `golangci-lint`，因此编辑器的代码补全和 lint 也能正常工作。

## 编辑器配置（VS Code）

仓库自带 `.vscode/` 配置。打开仓库时，VS Code 会提示你安装推荐的扩展——**Go**
扩展和 **mise** 扩展。两个都接受并重新加载。该配置让 Go 扩展直接使用由 mise
固定的 `go` 和 `gopls`，因此代码补全、悬停提示、转到定义、保存时格式化以及
`golangci-lint` 都能正常工作——即使 VS Code 不是在 mise shell 中启动的。无需
全局安装 Go。（如果一开始什么都不起作用，等 Go 扩展安装完工具后重新加载窗口。）

注意：未解决的练习是**故意损坏的**，因此无法编译。
在把它修到能编译之前，gopls 无法在文件内提供补全或转到定义——这是预期现象，
不是配置问题。随着代码逐渐合法，IntelliSense 就会开始工作。

## 工作原理

1. TUI 会高亮下一个未完成的练习，并显示其文件路径。
2. 打开该文件，让它编译通过 / 通过测试。
3. 当你认为已经完成时，移除 `// I AM NOT DONE` 标记。
4. **保存**——golings 会重新运行练习。只有当测试通过**并且** `golangci-lint`
   没有问题时才会前进。

### 按键

| 按键 | 操作 |
| --- | --- |
| `↑` / `↓`（或 `k` / `j`） | 在练习之间移动 |
| `⏎` | 运行选中的练习 |
| `e` | 在 `$EDITOR` 中打开练习（vi/vim/emacs/code……） |
| `h` | 切换提示 |
| `r` | 将练习重置为初始状态 |
| `n` | 跳到下一个未完成的练习 |
| `/` | 按名称或主题搜索练习（输入以缩小范围，`⏎` 运行，`Esc` 取消） |
| `q` | 退出 |

### 连续打卡（Streak）

你的连续打卡天数是指**截至你最近一次完成练习为止，连续完成至少一道练习的天数。**
它从不以数字形式存储——golings 只在 `.golings-state.json` 中记录每次首次完成的
时间戳，而连续天数是在每次显示时由这些时间戳*推导*出来的。重置一道练习（`r`）
会移除它的完成记录，因此连续天数会自动调整；如果有一天没完成，下一次完成就会
开启新的连续记录，从 1 开始。

## 卡住时怎么办

帮助分为三个递进层级，让你只取自己需要的部分：

1. 每个文件中的 **`// FIXME` 注释**会告诉你*该做什么*——是提示，不是答案。
2. **提示**（TUI 中按 `h`，或 `./bin/golings hint <name>`）会在提示还不够时显示实际的代码。
3. **`solution` 分支**包含每道练习的完整参考答案，如果你想对比的话：

   ```sh
   git show solution:exercises/variables/variables1/main.go
   ```

   在伸手去拿答案之前，先试试前两种方式——重点在于自己写出代码。

## 保持更新

要拉取最新的练习和工具改进**又不丢失你的进度**，请运行：

```sh
mise run update
```

它会暂存你正在进行的练习修改，拉取更新，然后再恢复它们。你的完成记录
（`.golings-state.json`）未被跟踪，因此永远不会被改动——你的完成数量和连续
打卡天数在每次更新后都会保留。

## 其他命令

```sh
mise run list            # 列出所有练习及进度
mise run update          # 拉取最新内容，保留你的进度
./bin/golings hint <name>   # 打印提示
./bin/golings reset <name>  # 将练习恢复到初始状态
mise run test            # 测试工具本身（-race）
mise run lint            # 对工具源码运行 lint
```

下一步：浏览[目录](/catalog/)查看完整的学习路线。
