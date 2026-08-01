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
  summary: string
  // 项目特有
  stars?: number
  starsToday?: number
}
```

解析逻辑：
1. 按 `## ` 分割 sections
2. 通过 emoji 映射到 type（💼→news, 🗣→hackernews, 📄→arxiv, ⭐→github）
3. 每条按 `\d+. [title](url): summary` 正则提取
4. 无法解析时返回 null，触发 prose fallback

### D3: 卡片视觉主题

| 分类 | Emoji | 主题色 | 背景色 |
|------|-------|--------|--------|
| 行业动态 | 💼 | blue-600 | blue-50 |
| 社区热议 | 🗣 | amber-600 | amber-50 |
| 论文速递 | 📄 | emerald-600 | emerald-50 |
| 项目亮点 | ⭐ | violet-600 | violet-50 |

每张卡片结构：
```
┌─ header ──────────────────────────┐
│  💼 行业动态    │ 查看更多 ›        │
├───────────────────────────────────┤
│  ① 标题 → 摘要                    │
│  ② 标题 → 摘要                    │
│  ...                              │
└───────────────────────────────────┘
```

### D4: 降级策略

旧格式数据（无 emoji header）→ `brief-parser` 返回 null → `BriefCard.vue` 检测到 null 后回退到原有 prose 渲染，确保历史数据可读。

## Risks / Trade-offs

| 风险 | 缓解措施 |
|------|---------|
| LLM 输出的 emoji 不匹配预期 | Prompt 明确指定 emoji 且给出示例；解析器做模糊匹配（按中文名匹配） |
| LLM 输出格式不稳定 | 解析器容错设计——单条解析失败不影响其他 section；完全失败则 prose fallback |
| 旧格式数据的 emoji 兼容 | 解析器对无 emoji 的 section 按中文名硬映射（行业动态→💼） |
