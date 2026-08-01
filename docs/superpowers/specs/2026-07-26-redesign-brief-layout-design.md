---
comet_change: redesign-brief-layout
role: technical-design
canonical_spec: openspec
archived-with: 2026-07-27-redesign-brief-layout
status: final
---

# 每日简报排版重新设计

## 目标

解决当前每日简报以纯 Markdown 文案展示、分类区隔弱、视觉层次单一的问题。通过卡片式布局 + 结构化 LLM Prompt 输出，提升阅读体验。

## 文件改动清单

| 文件 | 操作 | 说明 |
|------|------|------|
| `backend/internal/application/brief/brief_service.go` | 修改 | `buildPrompt()` 输出格式增加 emoji header 和概览行 |
| `frontend/utils/brief-parser.ts` | 新增 | Section 解析器，将 Markdown 解析为结构化数据 |
| `frontend/components/BriefCard.vue` | 重构 | 引入解析器，卡片模式 + prose fallback |
| `frontend/pages/briefs/[date].vue` | 重构 | 复用卡片渲染逻辑 |
| `frontend/composables/useMockData.ts` | 更新 | Mock 数据同步新格式 |

## 1. LLM Prompt 新格式

`buildPrompt()` 输出的 prompt 指令要求 LLM 按以下格式返回：

```
# 今日精选

## 💼 行业动态

1. [Title](url): 中文摘要...

## 🗣 社区热议

1. [Title](url): 中文摘要...

## 📄 论文速递

1. [Title](url): 中文摘要...

## ⭐ 项目亮点

1. [owner/repo](url): 中文摘要...

archived-with: 2026-07-27-redesign-brief-layout
status: final
---

今日概览：行业动态 N 条 | 社区热议 N 条 | 论文速递 N 条 | 项目亮点 N 条
```

### emoji 映射表

| 分类 | Emoji | Section type |
|------|-------|-------------|
| 行业动态 | 💼 | news |
| 社区热议 | 🗣 | hackernews |
| 论文速递 | 📄 | arxiv |
| 项目亮点 | ⭐ | github |

### Prompt 指令要点

- 指定每个分类使用 `## <emoji> <分类名>` 格式
- 每项保持 `序号. [标题](链接): 中文摘要` 格式（15-30 字摘要）
- 项目亮点条目去掉原来的 `(⭐N, 今日+M)` 后缀（减少视觉噪音）
- 末尾用 `---` 分隔 + 概览汇总行
- 保留所有原始条目，不合并不删除
- 总字数 500-800 字

## 2. Section 解析器

新增 `frontend/utils/brief-parser.ts`，导出 `parseBrief(content: string): BriefSection[] | null`。

### 类型定义

```typescript
interface BriefSection {
  type: 'news' | 'hackernews' | 'arxiv' | 'github'
  emoji: string
  title: string
  items: BriefItem[]
}

interface BriefItem {
  index: number
  title: string
  url: string
  summary: string
}
```

### 解析流程

1. 按 `\n## ` 分割全文为 section 块数组
2. 每块匹配正则 `^##\s*(<emoji>)?\s*(.+)\n([\s\S]*)` 提取 emoji、标题、条目内容
3. 条目内容按行匹配 `(\d+)\.\s*\[(.+?)\]\((.+?)\)(?::\s*(.+))?`
4. 至少成功解析 1 个 section 才返回数组，否则返回 `null`

### 容错策略

- 某 section 内无合法条目 → 跳过该 section
- 某条目无 `: summary` → summary 置空字符串
- 完全无法解析 → 返回 `null`（触发 prose fallback）
- emoji 不匹配时按中文名做模糊匹配

## 3. 前端卡片渲染

### BriefCard.vue 重构

**状态保留**：loading / error / failed / generating 状态处理逻辑不变。

**新增卡片模式**：

```vue
<div v-else-if="sections" class="grid grid-cols-1 md:grid-cols-2 gap-4">
  <SectionCard v-for="section" :section :theme />
  <SummaryBar :sections :stats class="md:col-span-2" />
</div>
```

**Prose fallback**：

```vue
<div v-else class="prose prose-sm max-w-none" v-html="renderedContent" />
```

### SectionCard 渲染

```
┌─ border-l-4 + 主题色 ──────────────────┐
│  💼 行业动态                             │
├─────────────────────────────────────────┤
│  ① [OpenAI 发布 GPT-5](url): 摘要...   │
│  ② [Google AlphaFold 3](url): 摘要...   │
│  ...                                     │
└─────────────────────────────────────────┘
```

- 左侧 `border-l-4` 主题色线条
- Header 区域显示 emoji + 分类名
- 条目列表，使用圈号数字（① ② ③ ... ⑳）

### 主题色

| type | border | header bg | header text | item text |
|------|--------|-----------|-------------|-----------|
| news | blue-500 | blue-50 | blue-700 | gray-700 |
| hackernews | amber-500 | amber-50 | amber-700 | gray-700 |
| arxiv | emerald-500 | emerald-50 | emerald-700 | gray-700 |
| github | violet-500 | violet-50 | violet-700 | gray-700 |

### SummaryBar

- 所有分类条目计数汇总
- 例：`行业动态 4 条 | 社区热议 5 条 | 论文速递 3 条 | 项目亮点 5 条`
- 首页：`md:col-span-2` 跨两列；详情页：底部全宽

## 4. 详情页

`briefs/[date].vue` 改动最小：
- 导入 `parseBrief` 
- 使用与 BriefCard 相同的 SectionCard 渲染
- 单列满宽布局，不启用 grid
- 保留 prose fallback

## 5. 向后兼容

- `Brief.Content` 存储格式不变（仍为 markdown 文本）
- 旧格式数据 → `parseBrief` 返回 `null` → 走原有 prose 渲染
- 新旧切换对用户无感

## 6. 测试策略

| 范围 | 方法 |
|------|------|
| `brief-parser.ts` | vitest 单元测试 |
| BriefCard 渲染 | 现有 vitest 测试更新 |
| 后端 | 无需修改测试（prompt 格式变化不影响逻辑） |
| 构建 | `nuxi build` + `go build` + `go vet` |
