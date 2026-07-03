import { defineConfig } from 'vitepress'

export default defineConfig({
  title: 'RoleCheck Engine',
  description: 'Local-first MCP server for detecting ghost job postings',
  base: '/rolecheck-engine/',
  themeConfig: {
    nav: [
      { text: 'Guide', link: '/installation' },
      { text: 'Tools', link: '/tools' },
      { text: 'Go Library', link: '/library' },
      { text: 'GitHub', link: 'https://github.com/rolecheck/rolecheck-engine' },
    ],
    sidebar: [
      {
        text: 'Getting Started',
        items: [
          { text: 'Introduction', link: '/' },
          { text: 'Installation', link: '/installation' },
        ],
      },
      {
        text: 'Reference',
        items: [
          { text: 'MCP Tools', link: '/tools' },
          { text: 'Go Library API', link: '/library' },
        ],
      },
    ],
    socialLinks: [
      { icon: 'github', link: 'https://github.com/rolecheck/rolecheck-engine' },
    ],
    footer: {
      message: 'Released under the MIT License.',
      copyright: 'Copyright © 2026 RoleCheck',
    },
  },
})
