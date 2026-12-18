import { defineConfig } from 'vitepress'

export default defineConfig({
  title: 'GONDON',
  description: 'Run coding agents in isolated, reproducible Docker project environments.',
  lang: 'en-US',
  base: '/gondon/',

  themeConfig: {
    nav: [
      { text: 'Home', link: '/' },
      { text: 'Guide', link: '/installation' }
    ],
    sidebar: [
      {
        text: 'Getting started',
        items: [
          { text: 'Installation', link: '/installation' },
          { text: 'Quick start', link: '/quick-start' },
          { text: 'Git worktrees', link: '/worktrees' }
        ]
      },
      {
        text: 'Configuration',
        items: [
          { text: 'Overview', link: '/configuration/' },
          { text: 'Global configuration and inheritance', link: '/configuration/inheritance' },
          { text: 'Mounts', link: '/configuration/mounts' },
          { text: 'Environment variables', link: '/configuration/environment-variables' },
          { text: 'Editor support', link: '/configuration/editor-support' }
        ]
      },
      {
        text: 'Images and tooling',
        items: [
          { text: 'Overview', link: '/images/' },
          { text: 'Dockerfile fragments', link: '/images/dockerfile-fragments' },
          { text: 'Image cache', link: '/images/cache' }
        ]
      },
      {
        text: 'Networking',
        items: [
          { text: 'Network policy', link: '/networking/policy' },
          { text: 'Network audit', link: '/networking/audit' },
          { text: 'Discover destinations', link: '/networking/discover-destinations' }
        ]
      }
    ],
    socialLinks: [{ icon: 'github', link: 'https://github.com/pixel365/gondon' }],
    search: { provider: 'local' },
    editLink: {
      pattern: 'https://github.com/pixel365/gondon/edit/main/docs/:path'
    }
  }
})
