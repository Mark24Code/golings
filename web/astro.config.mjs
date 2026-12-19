// @ts-check
import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';
import sitemap from '@astrojs/sitemap';
// 由 `go run ./web/gen` 生成：已废弃的 /curriculum/* 页面 → /catalog。
import curriculumRedirects from './src/data/curriculum-redirects.json' with { type: 'json' };

// 通过自定义域名在根路径提供服务。
// （若要改用 GitHub 项目页面，请把 SITE 设为 github.io 源站，把 BASE 设为 '/golings'。）
const SITE = 'https://golings.madhan.app';
const BASE = '/';
const DESCRIPTION =
	'以 rustlings 的方式学 Go——149 个动手练习，一次修复一个，从变量到并发，内容更新至 Go 1.26。';

export default defineConfig({
	site: SITE,
	base: BASE,
	redirects: { ...curriculumRedirects },
	integrations: [
		sitemap(),
		starlight({
			title: 'golings',
			description: DESCRIPTION,
			logo: { src: './src/assets/golang.png' },
			customCss: ['./src/styles/hero.css'],
			favicon: '/favicon.svg',
			social: [
				{ icon: 'github', label: 'GitHub', href: 'https://github.com/madhank93/golings' },
			],
			// 应用于每个页面的 SEO / 社交分享元数据。
			head: [
				{ tag: 'meta', attrs: { property: 'og:type', content: 'website' } },
				{ tag: 'meta', attrs: { property: 'og:site_name', content: 'golings' } },
				{ tag: 'meta', attrs: { property: 'og:image', content: new URL(`${BASE}og.png`, SITE).href } },
				{ tag: 'meta', attrs: { property: 'og:image:width', content: '1200' } },
				{ tag: 'meta', attrs: { property: 'og:image:height', content: '630' } },
				{ tag: 'meta', attrs: { name: 'twitter:card', content: 'summary_large_image' } },
				{ tag: 'meta', attrs: { name: 'twitter:image', content: new URL(`${BASE}og.png`, SITE).href } },
				{ tag: 'link', attrs: { rel: 'apple-touch-icon', href: `${BASE}apple-touch-icon.png` } },
				{ tag: 'meta', attrs: { name: 'theme-color', content: '#00add8' } },
				{ tag: 'meta', attrs: { name: 'keywords', content: 'Go, Golang, rustlings, exercises, learn Go, golang tutorial, TUI' } },
			],
			sidebar: [
				{ label: '入门指南', slug: 'getting-started' },
				{ label: '目录', link: '/catalog/' },
			],
		}),
	],
});
