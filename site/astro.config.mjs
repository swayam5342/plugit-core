import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

export default defineConfig({
  site: 'https://core.plugit.swayam.li',
  vite: { server: { fs: { allow: ['..'] } } },
  integrations: [
    starlight({
      title: 'plugit-core',
      social: [{ icon: 'github', label: 'GitHub', href: 'https://github.com/swayam5342/plugit-core' }],
      customCss: ['./src/styles/theme.css'],
      components: { Hero: './src/components/Hero.astro' },
      tableOfContents: { minHeadingLevel: 2, maxHeadingLevel: 2 },
      sidebar: [
        { label: 'Start here', items: [{ autogenerate: { directory: 'start' } }] },
        { label: 'Tutorial', items: [{ autogenerate: { directory: 'tutorial' } }] },
        { label: 'Examples', items: [{ autogenerate: { directory: 'examples' } }] },
        { label: 'Concepts', items: [{ autogenerate: { directory: 'concepts' } }] },
        { label: 'Security', items: [{ autogenerate: { directory: 'security' } }] },
        { label: 'Reference', items: [{ autogenerate: { directory: 'reference' } }] },
      ],
    }),
  ],
});
