import type { BriefSection, BriefItem } from '~/types'

const EMOJI_TO_TYPE: Record<string, BriefSection['type']> = {
  '💼': 'news',
  '🗣': 'hackernews',
  '📄': 'arxiv',
  '⭐': 'github',
}

const NAME_TO_TYPE: Record<string, BriefSection['type']> = {
  '行业动态': 'news',
  '社区热议': 'hackernews',
  '论文速递': 'arxiv',
  '项目亮点': 'github',
}

const ITEM_RE = /(\d+)\.\s*\[(.+?)\]\((.+?)\)(?::\s*(.+))?/

/**
 * 将 LLM 输出的结构化 Markdown 简报解析为 BriefSection 数组。
 * 完全无法解析时返回 null，由调用方决定 prose fallback。
 */
export function parseBrief(content: string): BriefSection[] | null {
  const blocks = content.split('\n## ')
  if (blocks.length < 2) {
    // 没有 `##` 分隔 —— 不是新版结构化格式
    return null
  }

  const sections: BriefSection[] = []

  for (const block of blocks) {
    const firstLine = block.split('\n')[0]
    // 跳过 # 一级标题行
    if (firstLine.startsWith('# ')) {
      continue
    }
    // 跳过 --- 分隔线和概览行
    if (firstLine.startsWith('---') || firstLine.startsWith('今日概览')) {
      continue
    }

    const { emoji, title } = extractHeader(firstLine)
    if (!title) {
      continue
    }

    const type = resolveType(emoji, title)
    if (!type) {
      continue
    }

    const body = block.slice(firstLine.length).trim()
    const items = parseItems(body)
    if (items.length === 0) {
      continue
    }

    sections.push({
      type,
      emoji: emoji || emojiForType(type),
      title,
      items,
    })
  }

  return sections.length > 0 ? sections : null
}

/**
 * 从 section 首行提取 emoji 和标题。
 * emoji 可能是多字节 Unicode，也可能不存在（旧格式/LLM 遗漏）。
 */
function extractHeader(line: string): { emoji: string; title: string } {
  // 剥离可能残留的 `## ` 前缀（第一个 block 在 split('\n## ') 后可能保留它）
  const cleanLine = line.replace(/^##\s*/, '')
  // 尝试匹配行首的已知 emoji（逐个检查，不依赖 \p{Emoji}）
  for (const [e] of Object.entries(EMOJI_TO_TYPE)) {
    if (cleanLine.startsWith(e)) {
      const rest = cleanLine.slice(e.length).trim()
      return { emoji: e, title: rest }
    }
  }
  // 无 emoji —— 整行即标题
  return { emoji: '', title: cleanLine.trim() }
}

function resolveType(emoji: string, title: string): BriefSection['type'] | null {
  if (emoji && EMOJI_TO_TYPE[emoji]) {
    return EMOJI_TO_TYPE[emoji]
  }
  for (const [name, type] of Object.entries(NAME_TO_TYPE)) {
    if (title.includes(name)) {
      return type
    }
  }
  return null
}

function emojiForType(type: BriefSection['type']): string {
  const map: Record<BriefSection['type'], string> = {
    news: '💼',
    hackernews: '🗣',
    arxiv: '📄',
    github: '⭐',
  }
  return map[type]
}

function parseItems(body: string): BriefItem[] {
  const items: BriefItem[] = []
  for (const line of body.split('\n')) {
    const m = line.match(ITEM_RE)
    if (m) {
      items.push({
        index: parseInt(m[1], 10),
        title: m[2],
        url: m[3],
        summary: m[4] ?? '',
      })
    }
  }
  return items
}

/**
 * 将数字转换为圈号数字（①②③...⑳）。
 * 超过 20 则返回原始数字字符串。
 */
export function toCircledNumber(n: number): string {
  if (n < 1 || n > 20) return String(n)
  if (n <= 10) {
    return String.fromCharCode(0x2460 + (n - 1))
  }
  return String.fromCharCode(0x2469 + (n - 10))
}
