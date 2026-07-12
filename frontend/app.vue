<template>
  <div id="__nuxt">
    <NLoadingBarProvider>
      <NMessageProvider>
        <AppHeader />
        <main class="min-h-screen">
          <NuxtPage />
        </main>
        <footer class="border-t border-gray-200 bg-white py-6 mt-12">
          <div class="mx-auto max-w-7xl px-4 text-center text-sm text-gray-500">
            <p>AI Daily - 每日 AI 新闻 & GitHub 项目聚合</p>
            <p class="mt-1">数据来源: NewsAPI / Hacker News / ArXiv / GitHub Trending</p>
          </div>
        </footer>
      </NMessageProvider>
    </NLoadingBarProvider>
  </div>
</template>

<script setup lang="ts">
import { NLoadingBarProvider, NMessageProvider } from 'naive-ui'
</script>
