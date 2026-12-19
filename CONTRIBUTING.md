# 为 golings 做贡献

感谢你对为 `golings` 做贡献的兴趣。

如果你想为这个项目做贡献——无论是提交新 issue 还是添加代码——都可以在下面找到一些有用的信息。

## 添加一个练习

向项目添加新练习需要两步：在 `info.toml` 中添加练习元数据，并在 `exercises` 文件夹中创建相应的练习。

请按正确的顺序添加练习的元数据。练习会按照它们在 `info.toml` 文件中定义的顺序运行。如果你不确定顺序，可以在 pull request 中请求帮助。

下面是一个添加练习的示例：

```toml
[[exercises]]
name = "compile1"
path = "compile/compile1.go"
mode = "compile"
hint = "提示很酷"
```

可选的 `nudge`（错误是什么意思）和 `stronger`（在哪里改以及为什么）字段会添加分级提示，watch 模式会在 `hint` 之前显示它们，因为 `hint` 可能会直接泄露答案。

练习模式非常重要。它告诉 `golings` 如何运行该练习。如果你添加的练习只需要用户让它能够编译，请使用 `compile` 模式。如果它带有测试套件并且需要用户真正让测试通过，请使用 `test`。

### 在文件中描述任务

每个练习文件都以注释的形式携带自己的简短说明。golings 会解析第一条有意义的注释行，并把它作为练习的描述显示在 TUI 和文档站中。

```go
// variables4
// 让我编译通过！
//
// 看看当一个代码块用新类型复用同一个名字时会发生什么。

// I AM NOT DONE
package main
```

请让第一行注释保持简洁并且**不透露答案**——说明*要修什么*，绝不给出答案。只有学习者需要更多指引时，才在下面额外添加一两行。`// <name>`、`// 让我编译通过！` 和 `// I AM NOT DONE` 这些行会被忽略。

### 更新它的 playground 片段

目录为每道练习都链接了一个 Go Playground 片段，这样学习者可以在浏览器中尝试。分享 id 存放在 `web/src/data/playground.json` 中，以源码的哈希为键，而分享需要网络——站点构建环境中没有网络。因此在添加或编辑练习之后：

```sh
mise run playground-links   # 分享发生变化的练习
mise run gen-site           # 收录新的 id
```

跳过这一步也不会出问题：哈希不再匹配的练习只是会失去 ▶ Play 链接，`gen-site` 会打印出是哪些。

## 运行测试套件

```sh
mise run test
```

## Issue 与 pull request

有专门的模板会引导你提交 issue 或 pull request。

谢谢！❤️
