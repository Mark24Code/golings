# Starlight 入门套件：基础

[![Built with Starlight](https://astro.badg.es/v2/built-with-starlight/tiny.svg)](https://starlight.astro.build)

```
npm create astro@latest -- --template starlight
```

> 🧑‍🚀 **经验丰富的宇航员？** 删除这个文件，玩得开心！

## 🚀 项目结构

在你的 Astro + Starlight 项目中，你会看到以下文件夹和文件：

```
.
├── public/
├── src/
│   ├── assets/
│   ├── content/
│   │   └── docs/
│   └── content.config.ts
├── astro.config.mjs
├── package.json
└── tsconfig.json
```

Starlight 会在 `src/content/docs/` 目录中查找 `.md` 或 `.mdx` 文件。每个文件都会根据其文件名暴露为一个路由。

图片可以添加到 `src/assets/`，并在 Markdown 中用相对链接嵌入。

静态资源（例如 favicon）可以放在 `public/` 目录中。

## 🧞 命令

所有命令都在项目根目录下、从终端中运行：

| 命令                   | 操作                                           |
| :------------------------ | :----------------------------------------------- |
| `npm install`             | 安装依赖                            |
| `npm run dev`             | 在 `localhost:4321` 启动本地开发服务器      |
| `npm run build`           | 将生产站点构建到 `./dist/`          |
| `npm run preview`         | 在部署前本地预览构建结果     |
| `npm run astro ...`       | 运行 CLI 命令，例如 `astro add`、`astro check` |
| `npm run astro -- --help` | 获取 Astro CLI 的使用帮助                     |

## 👀 想了解更多？

查看 [Starlight 的文档](https://starlight.astro.build/)，阅读 [Astro 文档](https://docs.astro.build)，或者加入 [Astro Discord 服务器](https://astro.build/chat)。
