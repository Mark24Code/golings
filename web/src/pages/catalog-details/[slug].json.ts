// 按练习的详情（损坏的源码、提示、解答），预渲染为静态 JSON，
// 在打开 /catalog 模态框时获取。把它放在 catalog.astro 之外，
// 可以避免 149 个练习的代码随表格一起加载——同时在被请求之前
// 不会把剧透带到页面上。
import type { APIRoute } from 'astro';
import { CATALOG } from '../../data/catalog';

type MdModule = {
  frontmatter: Record<string, unknown>;
  // Astro 5 异步解析编译后的 markdown。
  compiledContent: () => Promise<string>;
};

// Astro 在构建时把它们编译为 HTML；以裸文件名作为键。
const DETAILS = Object.fromEntries(
  Object.entries(import.meta.glob('../../data/lesson-details/*.md', { eager: true })).map(
    ([path, mod]) => [path.split('/').pop()!.replace(/\.md$/, ''), mod as MdModule]
  )
);

export function getStaticPaths() {
  return CATALOG.map((e) => ({ params: { slug: e.slug } }));
}

export const GET: APIRoute = async ({ params }) => {
  const slug = params.slug!;
  const detail = DETAILS[slug];
  return new Response(
    JSON.stringify({ slug, detail: detail ? await detail.compiledContent() : null }),
    { headers: { 'Content-Type': 'application/json' } }
  );
};
