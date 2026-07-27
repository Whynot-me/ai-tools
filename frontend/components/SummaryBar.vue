<template>
  <div class="rounded-xl border border-gray-200 bg-gray-50 px-4 py-3 text-center text-sm text-gray-500">
    <span v-for="(stat, i) in stats" :key="stat.label">
      <template v-if="i > 0"> | </template>
      {{ stat.label }} {{ stat.count }} 条
    </span>
    <span v-if="stats.length === 0">暂无数据</span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { BriefSection } from '~/types'

const props = defineProps<{
  sections: BriefSection[]
}>()

const labelMap: Record<BriefSection['type'], string> = {
  news: '行业动态',
  hackernews: '社区热议',
  arxiv: '论文速递',
  github: '项目亮点',
}

const stats = computed(() =>
  props.sections.map(s => ({
    label: labelMap[s.type] || s.title,
    count: s.items.length,
  }))
)
</script>
