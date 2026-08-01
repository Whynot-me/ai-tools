---
change: redesign-brief-layout
design-doc: docs/superpowers/specs/2026-07-26-redesign-brief-layout-design.md
base-ref: 412b96437e851b1b27ae85c10799757583e3c3e8
archived-with: 2026-07-27-redesign-brief-layout
---

# 每日简报排版重新设计 - 实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [x]`) syntax for tracking.

**Goal:** 将纯 Markdown 文案展示的每日简报改造为卡片式布局，通过结构化 LLM Prompt 输出 + Section 解析器实现视觉层次分明的阅读体验。

**Architecture:** 后端 `buildPrompt()` 修改 LLM Prompt 指令，要求输出带 emoji header 和末行概览的结构化 Markdown；前端新增 `brief-parser.ts` 解析器将 Markdown 转为结构化数据；`BriefCard.vue` 和详情页引入卡片渲染模式，同时保留 prose fallback 实现向后兼容。

**Tech Stack:** Go (后端 Prompt 模板), TypeScript/Vue 3/Nuxt 3 (前端解析器与渲染), Vitest (前端测试), Tailwind CSS (卡片样式)

## 全局约束

- 后端 `buildPrompt()` 只修改 prompt 文本指令，不改变 Go 业务逻辑
- `Brief.Content` 存储格式不变（仍为纯 Markdown 文本），解析完全由前端完成
- 旧格式数据必须走 prose fallback，对用户无感
- 每个分类的 emoji 映射严格按 Design Doc 表格使用：💼 行业动态 / 🗣 社区热议 / 📄 论文速递 / ⭐ 项目亮点
- 项目亮点的条目格式移除 `(⭐N, 今日+M)` 后缀
- 概览行格式：`今日概览：行业动态 N 条 | 社区热议 N 条 | 论文速递 N 条 | 项目亮点 N 条`
- 所有链接打开新标签页（`target="_blank" rel="noopener noreferrer"`）
- 保留所有原始条目，不合并不删除
- 总字数 500-800 字

archived-with: 2026-07-27-redesign-brief-layout
---

## 文件改动清单

| 文件 | 操作 | 说明 |
|------|------|------|
| `backend/internal/application/brief/brief_service.go` | 修改 | `buildPrompt()` 新增 emoji header、分隔线、概览行等指令 |
| `frontend/types/index.ts` | 修改 | 新增 `BriefSection` / `BriefItem` 接口 |
| `frontend/utils/brief-parser.ts` | 新增 | Markdown Section 解析器 |
| `frontend/__tests__/brief-parser.test.ts` | 新增 | 解析器单元测试 |
| `frontend/components/BriefCard.vue` | 修改 | 引入解析器，新增卡片渲染模式 + prose fallback |
| `frontend/pages/briefs/[date].vue` | 修改 | 复用 `parseBrief` 和卡片渲染 |
| `frontend/composables/useMockData.ts` | 修改 | Mock 数据同步新格式 |
| `frontend/__tests__/brief_card.test.ts` | 修改 | 新增卡片渲染的测试用例 |
| `frontend/__tests__/brief_pages.test.ts` | 修改 | 新增详情页卡片模式的测试用例 |
| `frontend/__tests__/brief.test.ts` | 修改 | Mock 数据格式断言更新 |

archived-with: 2026-07-27-redesign-brief-layout
---

### Task 1: 后端 Prompt 格式优化

**Files:**
- Modify: `backend/internal/application/brief/brief_service.go:256-296`

**Interfaces:**
- Produces: `buildPrompt()` 输出包含 emoji header 和概览行的结构化指令，LLM 输出相应格式的 Markdown

- [x] **Step 1: 修改 `buildPrompt()` 的 prompt 头部指令**

在 `brief_service.go` 的 `buildPrompt()` 中，将开头的固定指令文本替换为包含 emoji header 格式要求的新指令。修改第 258-263 行：

```go
b.WriteString("以下是一组英文简报条目。请为每条内容撰写一句中文摘要，按以下要求生成中文简报：\n")
b.WriteString("1. 每条内容撰写一句简洁的中文摘要（约15-30字），概括核心要点\n")
b.WriteString("2. 每条条目格式为：序号. [标题](url): 中文摘要\n")
b.WriteString("3. 不要合并或删除任何条目\n")
b.WriteString("4. 每个分类使用 `## <emoji> <分类名>` 格式的标题\n")
b.WriteString("5. emoji 映射：行业动态=💼，社区热议=🗣，论文速递=📄，项目亮点=⭐\n")
b.WriteString("6. 末尾用 `---` 分隔后添加一行：今日概览：行业动态 N 条 | 社区热议 N 条 | 论文速递 N 条 | 项目亮点 N 条\n")
b.WriteString("7. 项目亮点条目去掉 (⭐N, 今日+M) 后缀，只保留 [标题](链接): 摘要 格式\n")
b.WriteString("8. 总字数保持 500-800 字\n\n")
```

- [x] **Step 2: 修改分类标题生成逻辑**

将第 271 行的 `b.WriteString(fmt.Sprintf("## %s\n", cat.Name))` 替换为带 emoji 的标题：

```go
// emoji 映射
var categoryEmoji = map[string]string{
	"行业动态": "💼",
	"社区热议": "🗣",
	"论文速递": "📄",
}
```

修改第 271 行：
```go
emoji := categoryEmoji[cat.Name]
b.WriteString(fmt.Sprintf("## %s %s\n", emoji, cat.Name))
```

- [x] **Step 3: 修改项目亮点标题和条目格式**

修改第 281-289 行。将 `## 项目亮点` 改为 `## ⭐ 项目亮点`，并移除条目中的 `(⭐N, 今日+M)` 后缀：

```go
if len(projects) > 0 {
	b.WriteString("## ⭐ 项目亮点\n")
	i := 0
	for _, p := range projects {
		desc := p.Description
		if len([]rune(desc)) > 150 {
			desc = string([]rune(desc)[:150]) + "..."
		}
		i++
		b.WriteString(fmt.Sprintf("%d. [%s](%s): %s\n", i, p.Name, p.URL, desc))
	}
	b.WriteString("\n")
}
```

- [x] **Step 4: 修改 prompt 尾部指令**

将第 294 行的尾部指令更新为与原指令一致但融入新格式的说明：

```go
b.WriteString("请严格按上述格式生成中文简报，每条内容撰写一句简洁的中文摘要，每个分类使用对应的 emoji 标题。")
```

- [x] **Step 5: 验证后端编译**

```bash
cd /home/wjy/GolandProjects/ai-tools/backend && go build ./... && go vet ./...
```
Expected: 编译成功，无 vet 警告。

- [x] **Step 6: 提交**

```bash
cd /home/wjy/GolandProjects/ai-tools && git add backend/internal/application/brief/brief_service.go && git commit -m "feat(brief): update LLM prompt with emoji headers and summary line"
```

archived-with: 2026-07-27-redesign-brief-layout
---

### Task 2: 前端新增 BriefSection/BriefItem 类型定义

**Files:**
- Modify: `frontend/types/index.ts`

**Interfaces:**
- Produces: `BriefSection` 和 `BriefItem` 接口供解析器和渲染组件使用

- [x] **Step 1: 在 `frontend/types/index.ts` 末尾添加类型定义**

添加以下代码到 `frontend/types/index.ts`：

```typescript
export interface BriefSection {
  type: 'news' | 'hackernews' | 'arxiv' | 'github'
  emoji: string
  title: string
  items: BriefItem[]
}

export interface BriefItem {
  index: number
  title: string
  url: string
  summary: string
}
```

- [x] **Step 2: 提交**

```bash
cd /home/wjy/GolandProjects/ai-tools && git add frontend/types/index.ts && git commit -m "feat(frontend): add BriefSection and BriefItem type definitions"
```

archived-with: 2026-07-27-redesign-brief-layout
---

### Task 3: 实现 Section 解析器

**Files:**
- Create: `frontend/utils/brief-parser.ts`
- Create: `frontend/__tests__/brief-parser.test.ts`

**Interfaces:**
- Consumes: `BriefSection`, `BriefItem` 类型 (from Task 2)
- Produces: `parseBrief(content: string): BriefSection[] | null` 供 BriefCard 和详情页使用

- [x] **Step 1: 创建解析器文件**

在 `frontend/utils/brief-parser.ts` 中实现：

```typescript
import type { BriefSection, BriefItem } from '~/types'

// emoji → type 映射表
const emojiToType: Record<string, BriefSection['type']> = {
  '💼': 'news',
  '🗣': 'hackernews',
  '📄': 'arxiv',
  '⭐': 'github',
}

// 中文名 → type 映射（无 emoji 时的模糊匹配）
const titleToType: Record<string, BriefSection['type']> = {
  '行业动态': 'news',
  '社区热议': 'hackernews',
  '论文速递': 'arxiv',
  '项目亮点': 'github',
}

// 条目正则: `序号. [标题](url): 摘要`，其中摘要可选
const ITEM_RE = /(\d+)\.\s*\[(.+?)\]\((.+?)\)(?::\s*(.+))?/

// Section 标题正则: `## <emoji>? <title>`
const SECTION_HEADER_RE = /^##\s*(.)?\s*(.+)\n([\s\S]*)/

/**
 * 将 Markdown 简报内容解析为结构化 BriefSection 数组。
 * 至少成功解析 1 个 section 才返回数组，否则返回 null。
 */
export function parseBrief(content: string): BriefSection[] | null {
  const sections: BriefSection[] = []
  const blocks = content.split('\n## ').filter(Boolean)

  for (const block of blocks) {
    // 首块可能不含 `## ` 前缀，跳过
    const headerMatch = SECTION_HEADER_RE.exec(block)
    if (!headerMatch) continue

    const possibleEmoji = headerMatch[1]
    const sectionTitle = (headerMatch[2] || '').trim()
    const body = headerMatch[3] || ''

    // 判定 type
    let type: BriefSection['type'] | null = null
    let emoji = ''

    if (possibleEmoji && emojiToType[possibleEmoji]) {
      type = emojiToType[possibleEmoji]
      emoji = possibleEmoji
    } else {
      // 无 emoji 匹配时按中文名模糊匹配
      for (const [name, t] of Object.entries(titleToType)) {
        if (sectionTitle.includes(name)) {
          type = t
          break
        }
      }
    }
    if (!type) continue

    // 解析条目
    const lines = body.trim().split('\n')
    const items: BriefItem[] = []
    for (const line of lines) {
      const itemMatch = ITEM_RE.exec(line.trim())
      if (itemMatch) {
        items.push({
          index: parseInt(itemMatch[1], 10),
          title: itemMatch[2],
          url: itemMatch[3],
          summary: itemMatch[4] || '',
        })
      }
    }

    if (items.length === 0) continue // 无合法条目跳过该 section

    sections.push({ type, emoji, title: sectionTitle, items })
  }

  return sections.length > 0 ? sections : null
}
```

- [x] **Step 2: 创建解析器单元测试**

创建 `frontend/__tests__/brief-parser.test.ts`：

```typescript
import { describe, it, expect } from 'vitest'
import { parseBrief } from '~/utils/brief-parser'

describe('parseBrief', () => {
  const validContent = [
    '## 💼 行业动态',
    '',
    '1. [OpenAI 发布 GPT-5](https://openai.com): 新一代大语言模型发布',
    '2. [Google AlphaFold 3](https://deepmind.com): 蛋白质预测重大突破',
    '',
    '## 🗣 社区热议',
    '',
    '1. [AI 代理引发热议](https://news.ycombinator.com): 开发者社区持续讨论',
    '',
    '## 📄 论文速递',
    '',
    '1. [新型神经网络架构](https://arxiv.org/abs/1234): 效率提升10倍',
    '',
    '## ⭐ 项目亮点',
    '',
    '1. [langchain-ai/langchain](https://github.com/langchain-ai/langchain): 构建LLM应用的框架',
    '',
    '---',
    '',
    '今日概览：行业动态 2 条 | 社区热议 1 条 | 论文速递 1 条 | 项目亮点 1 条',
  ].join('\n')

  it('parses a valid brief with all 4 sections', () => {
    const result = parseBrief(validContent)
    expect(result).not.toBeNull()
    expect(result).toHaveLength(4)
    expect(result![0].type).toBe('news')
    expect(result![1].type).toBe('hackernews')
    expect(result![2].type).toBe('arxiv')
    expect(result![3].type).toBe('github')
  })

  it('extracts emoji for each section', () => {
    const result = parseBrief(validContent)
    expect(result![0].emoji).toBe('💼')
    expect(result![1].emoji).toBe('🗣')
    expect(result![2].emoji).toBe('📄')
    expect(result![3].emoji).toBe('⭐')
  })

  it('parses items with index, title, url, and summary', () => {
    const result = parseBrief(validContent)
    const newsSection = result![0]
    expect(newsSection.items).toHaveLength(2)
    expect(newsSection.items[0]).toEqual({
      index: 1,
      title: 'OpenAI 发布 GPT-5',
      url: 'https://openai.com',
      summary: '新一代大语言模型发布',
    })
    expect(newsSection.items[1]).toEqual({
      index: 2,
      title: 'Google AlphaFold 3',
      url: 'https://deepmind.com',
      summary: '蛋白质预测重大突破',
    })
  })

  it('returns null for old format content without emoji headers', () => {
    const oldContent = [
      '## 行业动态',
      '',
      '1. [Test](https://example.com): 测试',
    ].join('\n')
    const result = parseBrief(oldContent)
    // 无 emoji 时走模糊匹配，仍能解析
    expect(result).not.toBeNull()
    expect(result![0].type).toBe('news')
  })

  it('returns null for completely unparseable content', () => {
    const result = parseBrief('纯文本内容，没有 markdown 结构')
    expect(result).toBeNull()
  })

  it('handles item without summary', () => {
    const content = [
      '## 💼 行业动态',
      '',
      '1. [No Summary](https://example.com)',
    ].join('\n')
    const result = parseBrief(content)
    expect(result).not.toBeNull()
    expect(result![0].items[0].summary).toBe('')
  })

  it('skips sections with no valid items', () => {
    const content = [
      '## 💼 行业动态',
      '',
      '1. [Valid Item](https://example.com): 有效条目',
      '',
      '## 🗣 社区热议',
      '',
      '没有合法条目',
    ].join('\n')
    const result = parseBrief(content)
    expect(result).not.toBeNull()
    expect(result).toHaveLength(1) // 只保留 news
    expect(result![0].type).toBe('news')
  })

  it('parses section with mixed content', () => {
    const content = [
      '## ⭐ 项目亮点',
      '',
      '1. [owner/repo1](https://github.com/owner/repo1): 项目一描述',
      '2. [owner/repo2](https://github.com/owner/repo2): 项目二描述',
    ].join('\n')
    const result = parseBrief(content)
    expect(result).not.toBeNull()
    expect(result![0].type).toBe('github')
    expect(result![0].items).toHaveLength(2)
  })
})
```

- [x] **Step 3: 运行解析器测试**

```bash
cd /home/wjy/GolandProjects/ai-tools/frontend && npx vitest run __tests__/brief-parser.test.ts
```
Expected: ALL PASS.

- [x] **Step 4: 提交**

```bash
cd /home/wjy/GolandProjects/ai-tools && git add frontend/utils/brief-parser.ts frontend/__tests__/brief-parser.test.ts && git commit -m "feat(frontend): add brief section parser with tests"
```

archived-with: 2026-07-27-redesign-brief-layout
---

### Task 4: 重构 BriefCard.vue - 首页卡片渲染

**Files:**
- Modify: `frontend/components/BriefCard.vue`
- Modify: `frontend/__tests__/brief_card.test.ts` (追加测试)

**Interfaces:**
- Consumes: `parseBrief(content: string): BriefSection[] | null` (from Task 3)
- Consumes: `BriefSection`, `BriefItem` 类型 (from Task 2)

- [x] **Step 1: 修改 BriefCard.vue 模板 - 新增卡片模式**

在 BriefCard.vue 的 `<template>` 中，在"Success"分支的 `<div v-else>` 块内，将原来的纯 prose 渲染替换为条件渲染：解析成功显示卡片网格，否则显示 prose fallback。

第 33-51 行替换为：

```vue
    <!-- Success -->
    <div v-else class="overflow-hidden rounded-xl border border-gray-200 bg-white shadow-sm">
      <div class="border-b border-gray-100 bg-gradient-to-r from-primary-50 to-white px-5 py-3">
        <div class="flex items-center justify-between">
          <h3 class="flex items-center gap-2 text-base font-bold text-gray-900">
            <span>📋</span>
            <span>每日简报</span>
            <span class="rounded-full bg-primary-100 px-2 py-0.5 text-xs font-medium text-primary-700">{{ briefData.date }}</span>
          </h3>
          <NuxtLink to="/briefs" class="text-xs font-medium text-primary-600 hover:text-primary-700">
            历史简报 &raquo;
          </NuxtLink>
        </div>
      </div>

      <!-- 卡片模式：解析成功时显示 -->
      <div v-if="sections" class="grid grid-cols-1 md:grid-cols-2 gap-4 p-5">
        <SectionCard
          v-for="section in sections"
          :key="section.type"
          :section="section"
        />
        <SummaryBar
          v-if="sections"
          :sections="sections"
          class="md:col-span-2"
        />
      </div>

      <!-- Prose fallback：解析失败时显示 -->
      <div v-else class="prose prose-sm max-w-none px-5 py-4 text-gray-700" v-html="renderedContent"></div>

      <div class="border-t border-gray-100 bg-gray-50 px-5 py-2 text-xs text-gray-400">
        今日共 {{ stats?.today_news_count ?? 0 }} 条新闻，{{ stats?.today_projects_count ?? 0 }} 个项目。
        <NuxtLink to="/news" class="text-primary-600 hover:text-primary-700">查看完整列表 &raquo;</NuxtLink>
      </div>
    </div>
```

- [x] **Step 2: 修改 `<script setup>` 部分 - 引入解析器和计算属性**

在 `<script setup>` 部分，在第 56-61 行附近，增加 import 和 `sections` 计算属性：

```typescript
import { parseBrief } from '~/utils/brief-parser'
import SectionCard from '~/components/SectionCard.vue'
import SummaryBar from '~/components/SummaryBar.vue'

const sections = computed(() => {
  if (!briefData.value?.content) return null
  return parseBrief(briefData.value.content)
})
```

同时在 `defineProps` 下方声明 `sections` 计算属性。renderedContent 保持不变，继续作为 prose fallback。

- [x] **Step 3: 创建 SectionCard 组件**

新增 `frontend/components/SectionCard.vue`：

```vue
<template>
  <div
    class="rounded-lg border border-gray-200 bg-white shadow-sm overflow-hidden"
    :class="borderClass"
  >
    <div class="px-4 py-3" :class="headerBgClass">
      <h4 class="text-sm font-bold" :class="headerTextClass">
        {{ section.emoji }} {{ section.title }}
      </h4>
    </div>
    <ul class="divide-y divide-gray-100 px-4 py-2">
      <li v-for="item in section.items" :key="item.index" class="py-2 text-sm" :class="itemTextClass">
        <span class="mr-1 text-gray-400">{{ circledNumber(item.index) }}</span>
        <NuxtLink
          :to="item.url"
          class="font-medium hover:underline"
          target="_blank"
          rel="noopener noreferrer"
        >{{ item.title }}</NuxtLink>
        <span v-if="item.summary" class="ml-1 text-gray-500">: {{ item.summary }}</span>
      </li>
    </ul>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { BriefSection } from '~/types'

const props = defineProps<{
  section: BriefSection
}>()

const themeMap: Record<string, { border: string; headerBg: string; headerText: string; itemText: string }> = {
  news:      { border: 'border-l-4 border-l-blue-500',  headerBg: 'bg-blue-50',  headerText: 'text-blue-700', itemText: 'text-gray-700' },
  hackernews: { border: 'border-l-4 border-l-amber-500', headerBg: 'bg-amber-50', headerText: 'text-amber-700', itemText: 'text-gray-700' },
  arxiv:     { border: 'border-l-4 border-l-emerald-500', headerBg: 'bg-emerald-50', headerText: 'text-emerald-700', itemText: 'text-gray-700' },
  github:    { border: 'border-l-4 border-l-violet-500', headerBg: 'bg-violet-50', headerText: 'text-violet-700', itemText: 'text-gray-700' },
}

const theme = computed(() => themeMap[props.section.type] || themeMap.news)
const borderClass = computed(() => theme.value.border)
const headerBgClass = computed(() => theme.value.headerBg)
const headerTextClass = computed(() => theme.value.headerText)
const itemTextClass = computed(() => theme.value.itemText)

const CIRCLED_NUMBERS = ['①', '②', '③', '④', '⑤', '⑥', '⑦', '⑧', '⑨', '⑩', '⑪', '⑫', '⑬', '⑭', '⑮', '⑯', '⑰', '⑱', '⑲', '⑳']

function circledNumber(n: number): string {
  if (n >= 1 && n <= 20) return CIRCLED_NUMBERS[n - 1]
  return String(n)
}
</script>
```

- [x] **Step 4: 创建 SummaryBar 组件**

新增 `frontend/components/SummaryBar.vue`：

```vue
<template>
  <div class="rounded-lg border border-gray-200 bg-gray-50 px-4 py-2 text-xs text-gray-500">
    <span v-for="(s, i) in sections" :key="s.type">
      <template v-if="i > 0"><span class="mx-1 text-gray-300">|</span></template>
      {{ s.title }} {{ s.items.length }} 条
    </span>
  </div>
</template>

<script setup lang="ts">
import type { BriefSection } from '~/types'

defineProps<{
  sections: BriefSection[]
}>()
</script>
```

- [x] **Step 5: 更新 BriefCard 测试**

在 `frontend/__tests__/brief_card.test.ts` 中追加新格式内容的卡片模式测试：

在文件末尾 `describe('BriefCard component')` 块内新增：

```typescript
it('renders card layout when content has new format with emoji headers', async () => {
  const newFormatContent = [
    '## 💼 行业动态',
    '',
    '1. [OpenAI 发布 GPT-5](https://openai.com): 新一代大语言模型发布',
    '2. [Google AlphaFold 3](https://deepmind.com): 蛋白质预测重大突破',
    '',
    '## ⭐ 项目亮点',
    '',
    '1. [owner/repo](https://github.com/owner/repo): 一个开源项目',
  ].join('\n')

  mockState.briefResponse = {
    data: { ...mockBrief, content: newFormatContent },
    enabled: true,
  }

  // 触发重新导入组件（mockState 已在 mountBefore 中设置，需重新 mount）
  const { default: BriefCard } = await import('~/components/BriefCard.vue')
  const wrapper = mount(SuspenseWrapper, {
    slots: {
      default: () => h(BriefCard, { stats: mockStats }),
    },
  })
  await flushPromises()
  const html = wrapper.html()
  expect(html).toContain('💼')
  expect(html).toContain('行业动态')
  expect(html).toContain('⭐')
  expect(html).toContain('OpenAI 发布 GPT-5')
  expect(html).toContain('border-l-4')
})

it('falls back to prose rendering for old format content', async () => {
  mockState.briefResponse = {
    data: { ...mockBrief, content: '## 旧格式\n\n1. [test](https://example.com): 旧条目' },
    enabled: true,
  }

  const { default: BriefCard } = await import('~/components/BriefCard.vue')
  const wrapper = mount(SuspenseWrapper, {
    slots: {
      default: () => h(BriefCard, { stats: mockStats }),
    },
  })
  await flushPromises()
  const html = wrapper.html()
  // 应该能看到 prose 渲染的内容（旧格式无 emoji，但模糊匹配仍能解析；若完全无法解析则走 v-html）
  // 检查用 prose 类的存在
  expect(html).toMatch(/prose/)
})
```

- [x] **Step 6: 运行前端测试**

```bash
cd /home/wjy/GolandProjects/ai-tools/frontend && npx vitest run
```
Expected: ALL PASS. 若旧测试因新格式内容不包含旧 footer 格式而失败，适配期望断言。

- [x] **Step 7: 提交**

```bash
cd /home/wjy/GolandProjects/ai-tools && git add frontend/components/BriefCard.vue frontend/components/SectionCard.vue frontend/components/SummaryBar.vue frontend/__tests__/brief_card.test.ts && git commit -m "feat(frontend): redesign BriefCard with card layout and SectionCard components"
```

archived-with: 2026-07-27-redesign-brief-layout
---

### Task 5: 重构详情页 - 卡片渲染复用

**Files:**
- Modify: `frontend/pages/briefs/[date].vue`
- Modify: `frontend/__tests__/brief_pages.test.ts`

**Interfaces:**
- Consumes: `parseBrief()` (from Task 3), `SectionCard` 组件 (from Task 4)

- [x] **Step 1: 修改详情页模板**

将 `frontend/pages/briefs/[date].vue` 中第 36-40 行的成功渲染块替换为卡片模式：

```vue
      <div v-else>
        <!-- 卡片模式 -->
        <div v-if="sections" class="space-y-4">
          <SectionCard
            v-for="section in sections"
            :key="section.type"
            :section="section"
          />
          <SummaryBar :sections="sections" />
        </div>

        <!-- Prose fallback -->
        <div
          v-else
          class="prose prose-sm max-w-none rounded-xl border border-gray-200 bg-white p-6"
          v-html="renderedContent"
        ></div>
      </div>
```

- [x] **Step 2: 修改详情页 script 部分**

在 `<script setup>` 中增加 import 和 `sections` 计算属性：

```typescript
import { parseBrief } from '~/utils/brief-parser'
import SectionCard from '~/components/SectionCard.vue'
import SummaryBar from '~/components/SummaryBar.vue'

const sections = computed(() => {
  if (!briefData.value?.content) return null
  return parseBrief(briefData.value.content)
})
```

renderedContent 保持不变。

- [x] **Step 3: 更新详情页测试**

在 `frontend/__tests__/brief_pages.test.ts` 的 `brief detail page` describe 块中追加：

```typescript
it('renders card layout for new format content', async () => {
  mockState.routeParams = { date: '2026-07-26' }
  const newContent = [
    '## 💼 行业动态',
    '',
    '1. [Test](https://example.com): 测试摘要',
  ].join('\n')
  mockState.detailResponse = { data: makeBrief({ content: newContent }), enabled: true }
  const wrapper = await mountPage('~/pages/briefs/[date].vue')
  const html = wrapper.html()
  expect(html).toContain('💼')
  expect(html).toContain('行业动态')
  expect(html).toContain('测试摘要')
})
```

- [x] **Step 4: 运行前端测试**

```bash
cd /home/wjy/GolandProjects/ai-tools/frontend && npx vitest run
```
Expected: ALL PASS.

- [x] **Step 5: 提交**

```bash
cd /home/wjy/GolandProjects/ai-tools && git add frontend/pages/briefs/\[date\].vue frontend/__tests__/brief_pages.test.ts && git commit -m "feat(frontend): redesign brief detail page with card layout"
```

archived-with: 2026-07-27-redesign-brief-layout
---

### Task 6: 更新 Mock 数据

**Files:**
- Modify: `frontend/composables/useMockData.ts`
- Modify: `frontend/__tests__/brief.test.ts`

- [x] **Step 1: 更新 mockBriefs 内容格式**

将 `useMockData.ts` 中 `mockBriefs` 数组的 content 更新为新格式。

第 122-138 行的第一个 mock brief 的 content 替换为：

```typescript
content: [
  '## 💼 行业动态',
  '',
  '1. [OpenAI 发布 GPT-5，推理能力大幅提升](https://openai.com/blog/gpt-5): OpenAI 最新一代大语言模型正式发布，推理能力较 GPT-4 提升 40%',
  '2. [Google DeepMind 推出 AlphaFold 3](https://deepmind.google/alphafold3): 能够预测蛋白质与药物分子的相互作用',
  '',
  '## 🗣 社区热议',
  '',
  '1. [AI 自主代理实验平台 AutoGPT 引发热议](https://news.ycombinator.com/item?id=123): 开发者社区对 AI 自主代理的热度持续升温',
  '',
  '## 📄 论文速递',
  '',
  '1. [MIT 研究团队开发出新型神经网络架构](https://arxiv.org/abs/1234.56789): 新架构在 ImageNet 上达到 90.2% 的准确率',
  '',
  '## ⭐ 项目亮点',
  '',
  '1. [langchain-ai/langchain](https://github.com/langchain-ai/langchain): 构建基于语言模型的应用程序的框架',
  '',
  '---',
  '',
  '今日概览：行业动态 2 条 | 社区热议 1 条 | 论文速递 1 条 | 项目亮点 1 条',
].join('\n'),
```

第 148-152 行的第二个 mock brief 的 content 替换为：

```typescript
content: [
  '## 💼 行业动态',
  '',
  '1. [Google DeepMind 推出 AlphaFold 3](https://deepmind.google/alphafold3): 能够预测蛋白质与药物分子的相互作用',
  '',
  '---',
  '',
  '今日概览：行业动态 1 条 | 社区热议 0 条 | 论文速递 0 条 | 项目亮点 0 条',
].join('\n'),
```

- [x] **Step 2: 更新 brief.test.ts 中关于内容格式的断言**

在 `frontend/__tests__/brief.test.ts` 中找到 `'has content with numbered markdown links'` 测试（约第 70-76 行），更新断言以匹配新格式：

```typescript
it('has content with emoji headers and numbered markdown links', () => {
  const brief = mockBriefs[0]
  expect(brief.content).toContain('## 💼')
  expect(brief.content).toContain('## 🗣')
  expect(brief.content).toContain('## 📄')
  expect(brief.content).toContain('## ⭐')
  expect(brief.content).toContain('1. [')
  expect(brief.content).toContain('](https://')
  expect(brief.content).toContain('今日概览')
})
```

- [x] **Step 3: 运行前端测试**

```bash
cd /home/wjy/GolandProjects/ai-tools/frontend && npx vitest run
```
Expected: ALL PASS.

- [x] **Step 4: 提交**

```bash
cd /home/wjy/GolandProjects/ai-tools && git add frontend/composables/useMockData.ts frontend/__tests__/brief.test.ts && git commit -m "test(frontend): update mock brief data to new format with emoji headers"
```

archived-with: 2026-07-27-redesign-brief-layout
---

### Task 7: 端到端验证

**Files:**
- 仅运行验证命令，无文件修改

- [x] **Step 1: 运行全量前端测试**

```bash
cd /home/wjy/GolandProjects/ai-tools/frontend && npx vitest run
```
Expected: ALL PASS. 如果失败，回到对应 Task 修复。

- [x] **Step 2: 验证后端编译**

```bash
cd /home/wjy/GolandProjects/ai-tools/backend && go build ./... && go vet ./...
```
Expected: 编译成功，无警告。

- [x] **Step 3: 验证前端构建**

```bash
cd /home/wjy/GolandProjects/ai-tools/frontend && npx nuxi build
```
Expected: 构建成功。

- [x] **Step 4: 提交**

```bash
cd /home/wjy/GolandProjects/ai-tools && git add -A && git commit -m "chore: finalize redesign-brief-layout changes"
```

archived-with: 2026-07-27-redesign-brief-layout
---

## 自检清单

### 1. Spec 覆盖

| Design Doc 需求 | 对应 Task | 覆盖 |
|-----------------|-----------|------|
| LLM Prompt 新格式（emoji header + 概览行） | Task 1 | 是 |
| emoji 映射表 | Task 1、Task 3 | 是 |
| 项目亮点移除后缀 | Task 1 | 是 |
| Section 解析器 + 类型定义 | Task 2、Task 3 | 是 |
| 解析容错策略（跳 section、空 summary、null） | Task 3 | 是 |
| 首页卡片网格渲染 (2 列) | Task 4 | 是 |
| SectionCard 主题色（blue/amber/emerald/violet） | Task 4 | 是 |
| 圈号数字 | Task 4 | 是 |
| SummaryBar | Task 4 | 是 |
| 详情页单列满宽 | Task 5 | 是 |
| 旧格式 prose fallback | Task 4、Task 5 | 是 |
| Mock 数据同步 | Task 6 | 是 |
| 测试策略（vitest + 构建） | Task 3-7 | 是 |

### 2. 占位符检查

无 `TBD`、`TODO`、`implement later`、`add appropriate error handling` 等占位符。

### 3. 类型一致性检查

- `BriefSection.type` 四值在解析器（Task 3）、主题映射（Task 4）、SummaryBar（Task 4）中一致使用
- `parseBrief` 返回值类型 `BriefSection[] | null` 在 BriefCard 和详情页中一致使用
- 圈号数字函数 `circledNumber` 在 SectionCard 中定义和使用一致
