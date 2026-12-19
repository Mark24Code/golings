// 按主题的章节（该主题练习背后的长篇讲解），
// 预渲染为静态 JSON，由 /catalog 模态框按需获取。与练习详情出于同样原因
// 放在 catalog.astro 之外：否则 47 个章节会随表格一起加载。
import type { APIRoute } from 'astro';
import { TOPICS } from '../../data/catalog';

type MdModule = {
  frontmatter: Record<string, unknown>;
  // Astro 5 异步解析编译后的 markdown。
  compiledContent: () => Promise<string>;
};

// 由 `go run ./web/gen` 根据每个主题的 README 生成。
const CHAPTERS = Object.fromEntries(
  Object.entries(import.meta.glob('../../data/chapters/*.md', { eager: true })).map(
    ([path, mod]) => [path.split('/').pop()!.replace(/\.md$/, ''), mod as MdModule]
  )
);

export function getStaticPaths() {
  return Object.keys(TOPICS).map((topic) => ({ params: { topic } }));
}

export const GET: APIRoute = async ({ params }) => {
  const topic = params.topic!;
  const chapter = CHAPTERS[topic];
  return new Response(
    JSON.stringify({ topic, chapter: chapter ? await chapter.compiledContent() : null }),
    { headers: { 'Content-Type': 'application/json' } }
  );
};
