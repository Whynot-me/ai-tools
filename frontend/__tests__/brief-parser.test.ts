import { describe, it, expect } from 'vitest'
import { parseBrief, toCircledNumber } from '~/utils/brief-parser'

const sampleContent = `# 今日精选

## 💼 行业动态

1. [OpenAI 发布 GPT-5](https://example.com/gpt5): 最新一代大模型发布
2. [Google 推出新芯片](https://example.com/chip): 专为 AI 训练设计

## 🗣 社区热议

1. [Rust 在 AI 领域崛起](https://example.com/rust): 开发者社区讨论热烈

## 📄 论文速递

1. [Attention Is All You Need](https://example.com/attention): 经典 Transformer 论文回顾
2. [新扩散模型](https://example.com/diffusion): 图像生成质量大幅提升
3. [RLHF 改进](https://example.com/rlhf): 强化学习新方法

## ⭐ 项目亮点

1. [facebook/react](https://github.com/facebook/react): UI 框架最新特性

---

今日概览：行业动态 2 条 | 社区热议 1 条 | 论文速递 3 条 | 项目亮点 1 条`

describe('parseBrief', () => {
  it('parses standard structured markdown with all 4 sections', () => {
    const result = parseBrief(sampleContent)
    expect(result).not.toBeNull()
    expect(result).toHaveLength(4)

    // news section
    expect(result![0].type).toBe('news')
    expect(result![0].emoji).toBe('💼')
    expect(result![0].title).toBe('行业动态')
    expect(result![0].items).toHaveLength(2)
    expect(result![0].items[0].index).toBe(1)
    expect(result![0].items[0].title).toBe('OpenAI 发布 GPT-5')
    expect(result![0].items[0].url).toBe('https://example.com/gpt5')
    expect(result![0].items[0].summary).toBe('最新一代大模型发布')

    // hackernews section
    expect(result![1].type).toBe('hackernews')
    expect(result![1].emoji).toBe('🗣')
    expect(result![1].title).toBe('社区热议')
    expect(result![1].items).toHaveLength(1)

    // arxiv section
    expect(result![2].type).toBe('arxiv')
    expect(result![2].emoji).toBe('📄')
    expect(result![2].title).toBe('论文速递')
    expect(result![2].items).toHaveLength(3)

    // github section
    expect(result![3].type).toBe('github')
    expect(result![3].emoji).toBe('⭐')
    expect(result![3].title).toBe('项目亮点')
    expect(result![3].items).toHaveLength(1)
    expect(result![3].items[0].title).toBe('facebook/react')
  })

  it('returns null for unparseable content (old format)', () => {
    const oldContent = `## 行业动态

1. [title](url): 摘要`
    const result = parseBrief(oldContent)
    expect(result).toBeNull()
  })

  it('returns null for empty content', () => {
    expect(parseBrief('')).toBeNull()
  })

  it('returns null for content with no recognizable sections', () => {
    expect(parseBrief('一些纯文本内容\n没有 section header')).toBeNull()
  })

  it('skips malformed sections and returns valid ones', () => {
    const content = `# 今日精选

## 💼 行业动态

1. [有效条目](https://example.com): 正常摘要

## 🗣 社区热议

这行没有合法条目格式

## 📄 论文速递

1. [论文标题](https://example.com): 论文摘要`

    const result = parseBrief(content)
    expect(result).not.toBeNull()
    // 应该跳过 hackernews（无合法条目），保留 news 和 arxiv
    const types = result!.map(s => s.type)
    expect(types).toContain('news')
    expect(types).toContain('arxiv')
    expect(types).not.toContain('hackernews')
  })

  it('parses section without emoji using Chinese name fallback', () => {
    const content = `# Test

## 行业动态

1. [Test](https://example.com): 测试摘要`

    const result = parseBrief(content)
    expect(result).not.toBeNull()
    expect(result![0].type).toBe('news')
    // no emoji matched — fallback to empty string
    expect(result![0].emoji).toBe('💼') // filled by emojiForType
  })

  it('handles items without summary (no colon after url)', () => {
    const content = `# Test

## 💼 行业动态

1. [Title](https://example.com)`

    const result = parseBrief(content)
    expect(result).not.toBeNull()
    expect(result![0].items).toHaveLength(1)
    expect(result![0].items[0].summary).toBe('')
  })

  it('handles content with --- separator and summary line', () => {
    const content = `# 今日精选

## 💼 行业动态

1. [Item](https://example.com): 摘要

---

今日概览：行业动态 1 条`

    const result = parseBrief(content)
    expect(result).not.toBeNull()
    expect(result).toHaveLength(1)
    expect(result![0].type).toBe('news')
  })
})

it('parses content without # H1 header (first section retains ## prefix after split)', () => {
  const content = `## 💼 行业动态

1. [OpenAI 发布 GPT-5](https://example.com/gpt5): 最新一代大模型发布

## 🗣 社区热议

1. [Rust 在 AI 领域崛起](https://example.com/rust): 开发者社区讨论热烈`

  const result = parseBrief(content)
  expect(result).not.toBeNull()
  expect(result).toHaveLength(2)
  expect(result![0].type).toBe('news')
  // title must be clean (no '## ' prefix)
  expect(result![0].title).toBe('行业动态')
  expect(result![1].type).toBe('hackernews')
  expect(result![1].title).toBe('社区热议')
})

describe('toCircledNumber', () => {
  it('returns circled numbers for 1-10', () => {
    expect(toCircledNumber(1)).toBe('①')
    expect(toCircledNumber(2)).toBe('②')
    expect(toCircledNumber(3)).toBe('③')
    expect(toCircledNumber(10)).toBe('⑩')
  })

  it('returns circled numbers for 11-20', () => {
    expect(toCircledNumber(11)).toBe('⑪')
    expect(toCircledNumber(12)).toBe('⑫')
    expect(toCircledNumber(20)).toBe('⑳')
  })

  it('returns plain number for values outside 1-20 range', () => {
    expect(toCircledNumber(0)).toBe('0')
    expect(toCircledNumber(21)).toBe('21')
    expect(toCircledNumber(100)).toBe('100')
  })
})
