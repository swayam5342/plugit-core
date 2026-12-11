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
      sidebar: [{ label: 'Tutorial', items: [{ autogenerate: { directory: 'tutorial' } }] }],
    }),
  ],
});
