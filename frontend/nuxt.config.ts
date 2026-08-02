// https://nuxt.com/docs/api/configuration/nuxt-config
export default defineNuxtConfig({
  compatibilityDate: '2026-07-01',
  devtools: { enabled: false },
  modules: ['@nuxtjs/tailwindcss'],

  css: ['~/assets/css/main.css'],

  tailwindcss: {
    configPath: '~/tailwind.config.ts',
  },

  app: {
    head: {
      title: 'AI Daily - AI 新闻 & GitHub 项目日报',
      meta: [
        { name: 'viewport', content: 'width=device-width, initial-scale=1' },
        { name: 'description', content: '每日 AI 新闻和 GitHub 热门项目聚合' },
      ],
    },
  },

  runtimeConfig: {
    public: {
      apiBase: process.env.NUXT_PUBLIC_API_BASE ?? 'http://localhost:8080',
      useMock: process.env.NUXT_PUBLIC_USE_MOCK !== 'false',
    },
  },

  routeRules: {
    '/api/**': { proxy: 'http://backend:8088/api/**' },
  },

  build: {
    transpile: ['naive-ui'],
  },

  vite: {
    optimizeDeps: {
      include: ['naive-ui', 'date-fns'],
    },
  },
})
