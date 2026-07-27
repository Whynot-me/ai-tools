# Comet Design Handoff

- Change: redesign-brief-layout
- Phase: design
- Mode: compact
- Context hash: 4a0573e1e87c8a7d35b3cc3901ca455bf35dde0e228da4f6e59d1d81a16b5020

Generated-by: comet-handoff.sh

OpenSpec remains the canonical capability spec. This handoff is a deterministic, source-traceable context pack, not an agent-authored summary.

## openspec/changes/redesign-brief-layout/proposal.md

- Source: openspec/changes/redesign-brief-layout/proposal.md
- Lines: 1-31
- SHA256: 776ae79fc2c91596486a8f6b80199a315cb8f1e31949a14c40301dd33c6bcb68

```md
## Why

当前每日简报以纯 Markdown 文案展示，分类区隔弱、视觉层次单一，用户体验不佳。希望通过前端卡片式布局 + 优化 LLM Prompt 输出结构，提升阅读体验。

## What Changes

- **LLM Prompt 优化**: 在 `buildPrompt()` 中增加结构化分区标记和 emoji header，使输出格式更清晰可解析
- **新增 Section 解析工具**: 将 LLM 输出的 Markdown 按 section 解析为结构化数据（标题、条目列表、emoji）
- **BriefCard.vue 重新设计**: 首页卡片改为分类独立卡片渲染，每类有独立的视觉主题（色彩/图标）
- **简报详情页重设计**: `/briefs/[date]` 页面同样卡片化渲染，替换纯 prose 容器
- **Mock 数据更新**: `useMockData.ts` 中的示例数据同步为新格式
- **向后兼容**: 旧格式数据仍可降级显示，不破坏已有数据

## Capabilities

### New Capabilities
- `brief-content-structure`: LLM 输出内容的结构化标记格式定义，包含分区标记、emoji header、条目格式
- `brief-card-display`: 前端卡片式分类渲染，含 section 解析、主题配色、交互行为

### Modified Capabilities
- 无（本次不改动现有 spec）

## Impact

| 层 | 影响文件 | 改动类型 |
|----|---------|---------|
| 后端应用层 | `backend/internal/application/brief/brief_service.go` | 修改 Prompt |
| 前端组件 | `frontend/components/BriefCard.vue` | 重构 |
| 前端页面 | `frontend/pages/briefs/[date].vue` | 重构 |
| 前端 Mock | `frontend/composables/useMockData.ts` | 更新 |
| 前端工具 | 新增 `frontend/utils/brief-parser.ts` | 新增 |
```

## openspec/changes/redesign-brief-layout/design.md

- Source: openspec/changes/redesign-brief-layout/design.md
- Lines: 1-124
- SHA256: 8befd044e4852abb0dd206e2e64623bd0a2982d5b3360bc4a2f19421ba877541

[TRUNCATED]

```md
## Context

每日简报目前以纯 Markdown 文本存储在 `Brief.Content` 字段中，前端通过 `marked` 库渲染为 HTML 后注入 `prose` 容器。现有格式：

```
## 行业动态
1. [title](url): 摘要...

## 社区热议
1. [title](url): 摘要...
```

所有内容平铺在同一容器中，分类间视觉区隔弱，用户体验单一。

**约束条件：**
- `Brief.Content` 字段存储格式不变（不新增字段或表）
- 历史数据（旧格式 Markdown）需兼容显示
- LLM prompt 可自由调整格式，但必须保证 LLM 能稳定输出

## Goals / Non-Goals

**Goals:**
- 卡片式分类渲染：每类内容独立卡片，各有视觉主题
- LLM Prompt 输出结构化内容：含 emoji header、清晰的分区标记
- 前后端解耦：前端通过解析器将 Markdown 转化为结构化数据
- 向后兼容：旧格式数据降级显示（fallback 到 prose 容器）

**Non-Goals:**
- 修改 Brief 实体或数据库 schema
- 改变后端 API 响应结构
- 修改采集器或简报生成流程
- 响应式交互（折叠/展开等）

## Decisions

### D1: LLM Prompt 新格式

采用 emoji + 分隔线标记的结构化 Markdown：

```
# 今日精选

## 💼 行业动态

1. [标题](url): 中文摘要（15-30字）
2. ...

## 🗣 社区热议

1. [标题](url): 中文摘要
2. ...

---

今日概览：行业动态 N 条 | 社区热议 N 条 | 论文速递 N 条 | 项目亮点 N 条
```

**分区标记约定：**
- `## <emoji> <中文名>` 作为 section header
- emoji 作为分类标识：💼 行业动态 / 🗣 社区热议 / 📄 论文速递 / ⭐ 项目亮点
- `---` 分隔线后接概览信息

**备选方案：** 自定义 HTML 标签（如 `<section type="news">`）→ 但 LLM 输出 HTML 不稳定，Markdown 更可靠。

### D2: Section 解析器

新增 `frontend/utils/brief-parser.ts`，解析 Markdown 为结构化数组：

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
```

Full source: openspec/changes/redesign-brief-layout/design.md

## openspec/changes/redesign-brief-layout/tasks.md

- Source: openspec/changes/redesign-brief-layout/tasks.md
- Lines: 1-41
- SHA256: 40cb4d097201e5af60544e49e6ac2852fe37cc5e62a67ae86ba3269bf4815f94

```md
## 1. 后端 — 优化 LLM Prompt

- [ ] 1.1 修改 `buildPrompt()`，在 prompt 中指定 emoji header 格式（💼/🗣/📄/⭐），添加 `---` 分隔线和「今日概览」行
- [ ] 1.2 更新 `buildPrompt()` 中项目亮点的条目格式，使其与新的结构化格式保持一致

## 2. 前端 — 新增 Section 解析器

- [ ] 2.1 创建 `frontend/utils/brief-parser.ts`，实现 `parseBrief(content: string): BriefSection[] | null`
- [ ] 2.2 定义 `BriefSection` 和 `BriefItem` TypeScript 接口
- [ ] 2.3 实现 section 分割逻辑（按 `## <emoji> <name>` 正则匹配）
- [ ] 2.4 实现条目解析逻辑（按 `\d+. [title](url): summary` 正则提取）
- [ ] 2.5 实现 emoji→type 映射表及模糊匹配（无 emoji 时按中文名匹配）
- [ ] 2.6 实现完全无法解析时的 null 降级逻辑

## 3. 前端 — 重构 BriefCard.vue（首页）

- [ ] 3.1 导入 `parseBrief`，根据解析结果决定卡片模式或 prose 降级模式
- [ ] 3.2 实现卡片容器布局（`grid grid-cols-1 md:grid-cols-2`），4 类卡片网格排列
- [ ] 3.3 实现分类卡片组件/模板，含 emoji header + 标题 + 条目列表
- [ ] 3.4 实现分类主题色映射（blue/amber/emerald/violet）
- [ ] 3.5 实现条目渲染（圈号数字 ①②③ + 链接 + 摘要）
- [ ] 3.6 实现底部概览条（合并 section 统计信息）
- [ ] 3.7 保留 loading / error / generating / failed 状态的处理

## 4. 前端 — 重构详情页

- [ ] 4.1 修改 `briefs/[date].vue`，复用 `parseBrief` 和卡片渲染逻辑
- [ ] 4.2 实现详情页的卡片布局（单列满宽卡片）
- [ ] 4.3 保留 prose 降级渲染作为 fallback

## 5. 前端 — 更新 Mock 数据

- [ ] 5.1 更新 `useMockData.ts` 中的 `mockBriefs` 内容为新格式（含 emoji header + 今日概览行）
- [ ] 5.2 验证 mock 模式下首页和详情页显示正常

## 6. 验证

- [ ] 6.1 `cd frontend && npx vitest run` 确保前端测试通过
- [ ] 6.2 `cd backend && go build ./...` 确保后端编译通过
- [ ] 6.3 `cd backend && go vet ./...` 确保后端静态检查通过
- [ ] 6.4 `cd frontend && npx nuxi build` 确保前端构建通过
```

## openspec/changes/redesign-brief-layout/specs/brief-card-display/spec.md

- Source: openspec/changes/redesign-brief-layout/specs/brief-card-display/spec.md
- Lines: 1-73
- SHA256: 4f41d34ef428823b50f8f6b4f5a3e1a8a448810a13325701fd66527ed0543511

```md
## ADDED Requirements

### Requirement: Section parser parses structured markdown into typed data

The frontend SHALL provide a `parseBrief(content: string): BriefSection[] | null` function that parses the LLM output markdown into structured section data.

#### Scenario: Parse standard structured markdown
- **WHEN** the content contains `## 💼 行业动态` followed by `1. [title](url): summary` items
- **THEN** the parser SHALL return a BriefSection array with type `news`, emoji `💼`, title `行业动态`, and parsed items with correct index/title/url/summary fields

#### Scenario: Parse all 4 section types
- **WHEN** the content contains all 4 emoji-prefixed sections
- **THEN** the parser SHALL correctly identify types: news, hackernews, arxiv, github

#### Scenario: Fallback on unparseable content
- **WHEN** the content has no recognizable section headers (e.g., old format, or LLM deviates)
- **THEN** the parser SHALL return `null`

#### Scenario: Partial parse failure
- **WHEN** one section has malformed items but others are valid
- **THEN** the parser SHALL return the valid sections and skip the malformed one (fail gracefully per section)

### Requirement: BriefCard renders cards per section with distinct visual themes

The BriefCard component SHALL render each parsed section as an independent card with distinct colors based on section type.

#### Scenario: Card layout with section cards
- **WHEN** `parseBrief()` returns 4 valid sections
- **THEN** the component SHALL render 4 cards, each with a header showing emoji + section title, followed by numbered items

#### Scenario: Section color themes
- **WHEN** rendering a section card
- **THEN** 行业动态 SHALL use blue theme, 社区热议 SHALL use amber theme, 论文速递 SHALL use emerald theme, 项目亮点 SHALL use violet theme

#### Scenario: Prose fallback for unparseable content
- **WHEN** `parseBrief()` returns `null` (old format or unrecognized content)
- **THEN** the component SHALL fall back to standard prose rendering via `marked` + `DOMPurify`

### Requirement: Brief detail page uses same card layout

The `/briefs/[date]` detail page SHALL render brief content using the same card layout as BriefCard.

#### Scenario: Detail page with cards
- **WHEN** viewing a brief detail page with parseable content
- **THEN** the content area SHALL render section cards instead of prose container

#### Scenario: Detail page fallback
- **WHEN** viewing a brief detail page with unparseable content
- **THEN** the content area SHALL fall back to prose container rendering

### Requirement: Brief items display index, title link, and summary

Each rendered item in a section card SHALL display the item index, a clickable title link, and the Chinese summary text.

#### Scenario: Item rendering
- **WHEN** a parsed item has index=1, title="OpenAI发布GPT-5", url="https://...", summary="最新一代..."
- **THEN** the rendered output SHALL show "①" as the index, a clickable link "[OpenAI发布GPT-5]" opening in new tab, and the summary text "最新一代..."

#### Scenario: External links open in new tab
- **WHEN** rendering any item link
- **THEN** the link SHALL have `target="_blank"` and `rel="noopener noreferrer"`

### Requirement: Items use circled number style for index

Item indices SHALL use circled numbers (①, ②, ③, ... ⑳) instead of regular digits.

#### Scenario: Circled number display
- **WHEN** rendering items 1-10
- **THEN** they SHALL display as ① through ⑩
- **WHEN** rendering items 11-20
- **THEN** they SHALL display as ⑪ through ⑳
- **WHEN** rendering items beyond 20
- **THEN** they SHALL display as regular numbers (21, 22, ...)
```

## openspec/changes/redesign-brief-layout/specs/brief-content-structure/spec.md

- Source: openspec/changes/redesign-brief-layout/specs/brief-content-structure/spec.md
- Lines: 1-55
- SHA256: 68a34423ba342fd49f6e352914023d3dbafdb3bcd5faf241088324c4b3445047

```md
## ADDED Requirements

### Requirement: LLM outputs structured markdown with emoji section headers

The brief generation prompt SHALL instruct the LLM to output sections with emoji + Chinese name headers in the format `## <emoji> <name>`.

#### Scenario: All four sections present
- **WHEN** the LLM generates a brief with data from all 4 sources (newsapi, hackernews, arxiv, github)
- **THEN** the output SHALL contain exactly 4 sections: `## 💼 行业动态`, `## 🗣 社区热议`, `## 📄 论文速递`, `## ⭐ 项目亮点`

### Requirement: Each section header uses correct emoji mapping

The prompt SHALL specify fixed emoji mappings for each category.

#### Scenario: Emoji mapping
- **WHEN** the section is about 行业动态
- **THEN** the header SHALL be `## 💼 行业动态`
- **WHEN** the section is about 社区热议
- **THEN** the header SHALL be `## 🗣 社区热议`
- **WHEN** the section is about 论文速递
- **THEN** the header SHALL be `## 📄 论文速递`
- **WHEN** the section is about 项目亮点
- **THEN** the header SHALL be `## ⭐ 项目亮点`

### Requirement: Item format with numbered links and Chinese summaries

Each item SHALL follow the format: `N. [title](url): Chinese summary (15-30 characters)`

#### Scenario: Standard item format
- **WHEN** the LLM outputs an item for any section
- **THEN** it SHALL use `N. [title](url): summary` format where N is the 1-based index

### Requirement: Summary statistics line at the end

The brief SHALL end with a summary line after a `---` separator, showing per-section counts.

#### Scenario: Summary line format
- **WHEN** the brief contains sections with items
- **THEN** after all sections, a `---` separator SHALL appear, followed by `今日概览：行业动态 N 条 | 社区热议 N 条 | 论文速递 N 条 | 项目亮点 N 条`

### Requirement: All items preserved without merging or deletion

The prompt SHALL explicitly instruct the LLM to preserve all input items without merging or deleting any.

#### Scenario: Item count preserved
- **WHEN** the input has M items in a section
- **THEN** the output SHALL have exactly M items in that section

### Requirement: Total word count 500-800 characters

The prompt SHALL specify total output length of 500-800 Chinese characters.

#### Scenario: Length compliance
- **WHEN** the LLM generates the brief
- **THEN** the total content SHALL be between 500-800 Chinese characters
```

