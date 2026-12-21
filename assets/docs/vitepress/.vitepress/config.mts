import { defineConfig } from 'vitepress'

export default defineConfig({
  title: 'Utopia Daily',
  description: '模块化资讯聚合、分类及多渠道推送平台',
  cleanUrls: true,
  head: [
    ['link', { rel: 'icon', type: 'image/svg+xml', href: '/icon.svg' }]
  ],

  themeConfig: {
    logo: '/icon.svg',
    search: {
      provider: 'local'
    },
    socialLinks: [
      { icon: 'github', link: 'https://github.com/UtopiaXC/UtopiaDaily' }
    ],
    footer: {
      message: 'Documentation Powered by <a href="https://vitepress.dev/" target="_blank">VitePress</a>',
      copyright: 'Copyright © <a href="https://www.utopiaxc.com/" target="_blank">UtopiaXC</a>'
    }
  },

  locales: {
    root: {
      label: '简体中文',
      lang: 'zh-CN',
      description: '模块化资讯聚合、分类及多渠道推送平台',
      themeConfig: {
        nav: [
          { text: '首页', link: '/' },
          { text: '快速开始', link: '/introduction/getting-started' },
          { text: 'MCP 接入', link: '/integration/mcp' },
          { text: '插件开发', link: '/development/plugin-spec' },
          { text: '在线演示', link: 'https://daily.utopiaxc.com/' },
          {
            text: '获取',
            items: [
              { text: 'GitHub Releases', link: 'https://github.com/UtopiaXC/UtopiaDaily/releases' },
              { text: 'Docker 镜像', link: 'https://github.com/UtopiaXC/UtopiaDaily/pkgs/container/utopia_daily' }
            ]
          }
        ],
        sidebar: [
          {
            text: '开始使用',
            items: [
              { text: '项目介绍', link: '/introduction/what-is-utopia-daily' },
              { text: '快速开始', link: '/introduction/getting-started' }
            ]
          },
          {
            text: '账号权限',
            items: [
              { text: '角色权限', link: '/auth/roles' },
              { text: '用户管理', link: '/auth/users' },
              { text: '认证安全', link: '/auth/security' }
            ]
          },
          {
            text: '核心功能',
            items: [
              { text: '概览看板', link: '/features/overview' },
              { text: '抓取引擎', link: '/features/scrapers' },
              { text: '定时调度', link: '/features/schedule' },
              { text: '推送订阅', link: '/features/push' },
              { text: '分类模型', link: '/features/classification' },
              { text: '数据管理', link: '/features/data-manager' },
              { text: '前端主题', link: '/features/frontend-themes' },
              { text: '扩展商店', link: '/features/store' }
            ]
          },
          {
            text: '系统设置',
            items: [
              { text: '系统配置', link: '/settings/system' }
            ]
          },
          {
            text: '外部集成',
            items: [
              { text: 'MCP 服务', link: '/integration/mcp' }
            ]
          },
          {
            text: '扩展开发',
            items: [
              { text: '插件规范', link: '/development/plugin-spec' },
              { text: '主题规范', link: '/development/theme-spec' },
              { text: '商店协议', link: '/development/store-protocol' },
              { text: '项目结构', link: '/development/project-structure' }
            ]
          }
        ],
        outline: {
          label: '页面导航'
        },
        docFooter: {
          prev: '上一页',
          next: '下一页'
        },
        lastUpdated: {
          text: '最后更新于'
        },
        returnToTopLabel: '回到顶部',
        sidebarMenuLabel: '菜单',
        darkModeSwitchLabel: '外观',
        lightModeSwitchTitle: '切换到浅色模式',
        darkModeSwitchTitle: '切换到深色模式'
      }
    },
    en: {
      label: 'English',
      lang: 'en-US',
      link: '/en/',
      description: 'A modular platform for news aggregation, classification, and multi-channel delivery.',
      themeConfig: {
        nav: [
          { text: 'Home', link: '/en/' },
          { text: 'Quick Start', link: '/en/introduction/getting-started' },
          { text: 'MCP Server', link: '/en/integration/mcp' },
          { text: 'Plugin Dev', link: '/en/development/plugin-spec' },
          { text: 'Live Demo', link: 'https://daily.utopiaxc.com/' },
          {
            text: 'Download',
            items: [
              { text: 'GitHub Releases', link: 'https://github.com/UtopiaXC/UtopiaDaily/releases' },
              { text: 'Docker Image', link: 'https://github.com/UtopiaXC/UtopiaDaily/pkgs/container/utopia_daily' }
            ]
          }
        ],
        sidebar: [
          {
            text: 'Getting Started',
            items: [
              { text: 'Overview', link: '/en/introduction/what-is-utopia-daily' },
              { text: 'Quick Start', link: '/en/introduction/getting-started' }
            ]
          },
          {
            text: 'Access Control',
            items: [
              { text: 'Roles & Permissions', link: '/en/auth/roles' },
              { text: 'User Management', link: '/en/auth/users' },
              { text: 'Auth Security', link: '/en/auth/security' }
            ]
          },
          {
            text: 'Core Features',
            items: [
              { text: 'Dashboard Overview', link: '/en/features/overview' },
              { text: 'Scraper Engine', link: '/en/features/scrapers' },
              { text: 'Task Scheduler', link: '/en/features/schedule' },
              { text: 'Push Subscriptions', link: '/en/features/push' },
              { text: 'Classification Models', link: '/en/features/classification' },
              { text: 'Data Manager', link: '/en/features/data-manager' },
              { text: 'Frontend Themes', link: '/en/features/frontend-themes' },
              { text: 'Extension Store', link: '/en/features/store' }
            ]
          },
          {
            text: 'Settings',
            items: [
              { text: 'System Settings', link: '/en/settings/system' }
            ]
          },
          {
            text: 'Integration',
            items: [
              { text: 'MCP Server', link: '/en/integration/mcp' }
            ]
          },
          {
            text: 'Development',
            items: [
              { text: 'Plugin Specification', link: '/en/development/plugin-spec' },
              { text: 'Theme Specification', link: '/en/development/theme-spec' },
              { text: 'Store Protocol', link: '/en/development/store-protocol' },
              { text: 'Project Structure', link: '/en/development/project-structure' }
            ]
          }
        ],
        outline: {
          label: 'On this page'
        },
        docFooter: {
          prev: 'Previous page',
          next: 'Next page'
        }
      }
    }
  }
})
