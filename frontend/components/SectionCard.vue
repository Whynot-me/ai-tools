<template>
  <div class="overflow-hidden rounded-xl border border-gray-200 bg-white shadow-sm">
    <!-- Colored top border -->
    <div :class="`h-1 ${theme.border}`"></div>
    <!-- Header -->
    <div :class="`px-4 py-3 ${theme.headerBg}`">
      <h4 :class="`flex items-center gap-2 text-base font-bold ${theme.headerText}`">
        <span>{{ section.emoji }}</span>
        <span>{{ section.title }}</span>
      </h4>
    </div>
    <!-- Items list -->
    <div class="divide-y divide-gray-50 px-4 py-2">
      <div
        v-for="item in section.items"
        :key="item.index"
        class="flex gap-2 py-2 text-sm leading-relaxed"
      >
        <span :class="`mt-0.5 shrink-0 text-xs font-semibold ${theme.itemText}`">
          {{ toCircledNumber(item.index) }}
        </span>
        <div>
          <a
            :href="item.url"
            target="_blank"
            rel="noopener noreferrer"
            :class="`font-medium ${theme.linkText}`"
          >
            {{ item.title }}
          </a>
          <span v-if="item.summary" :class="`ml-1 ${theme.itemText}`">
            — {{ item.summary }}
          </span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { BriefSection } from '~/types'
import { toCircledNumber } from '~/utils/brief-parser'

const props = defineProps<{
  section: BriefSection
}>()

type ThemeSet = {
  border: string
  headerBg: string
  headerText: string
  itemText: string
  linkText: string
}

const themeMap: Record<BriefSection['type'], ThemeSet> = {
  news: {
    border: 'bg-blue-500',
    headerBg: 'bg-blue-50',
    headerText: 'text-blue-700',
    itemText: 'text-gray-600',
    linkText: 'text-blue-600 hover:text-blue-700',
  },
  hackernews: {
    border: 'bg-amber-500',
    headerBg: 'bg-amber-50',
    headerText: 'text-amber-700',
    itemText: 'text-gray-600',
    linkText: 'text-amber-600 hover:text-amber-700',
  },
  arxiv: {
    border: 'bg-emerald-500',
    headerBg: 'bg-emerald-50',
    headerText: 'text-emerald-700',
    itemText: 'text-gray-600',
    linkText: 'text-emerald-600 hover:text-emerald-700',
  },
  github: {
    border: 'bg-violet-500',
    headerBg: 'bg-violet-50',
    headerText: 'text-violet-700',
    itemText: 'text-gray-600',
    linkText: 'text-violet-600 hover:text-violet-700',
  },
}

const theme = computed(() => themeMap[props.section.type] || themeMap.news)
</script>
