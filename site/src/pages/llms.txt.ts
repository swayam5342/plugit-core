// llms.txt (https://llmstxt.org): every docs page, by sidebar section, built from the content collection so it can't go stale.
import type { APIRoute } from 'astro';
import { getCollection } from 'astro:content';

const sections: [string, string][] = [
  ['start', 'Start here'],
  ['tutorial', 'Tutorial'],
  ['examples', 'Examples'],
  ['concepts', 'Concepts'],
  ['security', 'Security'],
  ['reference', 'Reference'],
];

export const GET: APIRoute = async ({ site }) => {
  const docs = await getCollection('docs');
  const order = (d: (typeof docs)[number]) => d.data.sidebar?.order ?? Number.MAX_SAFE_INTEGER;
  const lines = [
    '# plugit-core',
    '',
    '> A Go library that turns an API description (OpenAPI 3.x, Swagger 2.0, Postman, GraphQL SDL or introspection, HAR) into a curated, safe MCP server. Module: github.com/swayam5342/plugit-core. Pre-1.0: the API can change in any release.',
    '',
    `- Docs home: ${new URL('/', site).href}`,
    '- Source: https://github.com/swayam5342/plugit-core',
    '- API reference: https://pkg.go.dev/github.com/swayam5342/plugit-core',
  ];
  for (const [dir, label] of sections) {
    const pages = docs
      .filter((d) => d.id === dir || d.id.startsWith(`${dir}/`))
      .sort((a, b) => order(a) - order(b) || a.id.localeCompare(b.id));
    if (!pages.length) continue;
    lines.push('', `## ${label}`, '');
    for (const p of pages) {
      const desc = p.data.description ? `: ${p.data.description}` : '';
      lines.push(`- [${p.data.title}](${new URL(`/${p.id}/`, site).href})${desc}`);
    }
  }
  return new Response(lines.join('\n') + '\n', { headers: { 'Content-Type': 'text/plain; charset=utf-8' } });
};
