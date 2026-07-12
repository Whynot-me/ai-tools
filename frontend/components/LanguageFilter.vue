<template>
  <div class="flex flex-wrap items-center gap-2">
    <button
      :class="modelValue === '' ? 'active' : ''"
      @click="$emit('update:modelValue', '')"
    >
      全部
    </button>
    <button
      v-for="lang in languages"
      :key="lang"
      :class="modelValue === lang ? 'active' : ''"
      @click="$emit('update:modelValue', lang)"
    >
      {{ lang }}
    </button>
  </div>
</template>

<script setup lang="ts">
defineProps<{
  languages: string[]
  modelValue: string
}>()

defineEmits<{
  'update:modelValue': [value: string]
}>()
</script>

<style scoped>
button {
  @apply px-3 py-1.5 rounded-lg text-sm font-medium transition-colors
         border border-gray-200 bg-white text-gray-600
         hover:bg-gray-50 hover:border-gray-300;
}
button.active {
  @apply bg-primary-50 text-primary-700 border-primary-200;
}
</style>
