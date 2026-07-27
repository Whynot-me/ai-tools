import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { defineComponent, h, computed, ref } from 'vue'
import type { Brief, Stats } from '~/types'

// Mocked response holder so per-test overrides can update after module import
const mockState = {
  briefResponse: { data: null as Brief | null, enabled: true },
  pending: false,
  error: null as any,
}

// Mock Nuxt's useRuntimeConfig, useAsyncData, and useFetch
vi.mock('nuxt/app', () => ({
  useRuntimeConfig: () => ({
    public: {
      apiBase: 'http://localhost:8080',
      useMock: true,
    },
  }),
  useFetch: vi.fn(),
  useAsyncData: vi.fn((_key: string, _fetcher: () => any) => {
    return {
      data: ref({ data: mockState.briefResponse.data, enabled: mockState.briefResponse.enabled }),
      pending: ref(mockState.pending),
      error: ref(mockState.error),
    }
  }),
  useState: vi.fn((_, init) => ({ value: init instanceof Function ? init() : init })),
  useRoute: vi.fn(() => ({ path: '/' })),
  useRouter: vi.fn(() => ({ push: vi.fn() })),
  NuxtLink: defineComponent({
    props: ['to'],
    setup(props, { slots }) {
      return () => h('a', { href: props.to }, slots.default?.())
    },
  }),
}))

// Mock useBrief composable - useBrief is auto-imported by Nuxt but not in tests
vi.mock('~/composables/useBrief', () => ({
  useBrief: () => ({
    getBriefToday: vi.fn(async () => ({
      code: 0,
      message: 'ok',
      data: {
        data: mockState.briefResponse.data,
        enabled: mockState.briefResponse.enabled,
      },
    })),
  }),
}))

const cardLayoutBriefContent = [
  '# 今日精选',
  '',
  '## 💼 行业动态',
  '',
  '1. [OpenAI 发布 GPT-5](https://openai.com/gpt5): 最新一代大模型发布',
  '',
  '## 🗣 社区热议',
  '',
  '1. [Rust 在 AI 领域崛起](https://example.com/rust): 开发者社区讨论热烈',
  '',
  '---',
  '',
  '今日概览：行业动态 1 条 | 社区热议 1 条',
].join('\n')

const mockBrief: Brief = {
  id: 1,
  date: '2026-07-26',
  content: '## 标题\n\n这是 **加粗** 文本。',
  status: 'succeeded',
  created_at: '2026-07-26T09:00:00Z',
  updated_at: '2026-07-26T09:00:00Z',
}

const mockStats: Stats = {
  today_news_count: 42,
  today_projects_count: 15,
  total_news_count: 500,
  last_collect_time: '2026-07-26T09:00:00Z',
  last_collect_status: 'completed',
  last_collect_run_id: 123,
  failed_sources: [],
  disabled_sources: [],
}

// Suspense wrapper for async setup components
const SuspenseWrapper = defineComponent({
  components: {},
  template: '<Suspense><slot /></Suspense>',
})

async function mountBriefCard(opts: {
  briefResponse?: { data: Brief | null; enabled: boolean } | null
  pending?: boolean
  error?: any
}) {
  if (opts.briefResponse === undefined) {
    mockState.briefResponse = { data: mockBrief, enabled: true }
  } else if (opts.briefResponse === null) {
    mockState.briefResponse = { data: null, enabled: true }
  } else {
    mockState.briefResponse = opts.briefResponse
  }
  mockState.pending = opts.pending ?? false
  mockState.error = opts.error ?? null

  const { default: BriefCard } = await import('~/components/BriefCard.vue')
  const wrapper = mount(SuspenseWrapper, {
    slots: {
      default: () => h(BriefCard, { stats: mockStats }),
    },
  })
  await flushPromises()
  return wrapper
}

describe('BriefCard component', () => {
  beforeEach(() => {
    vi.resetModules()
    mockState.briefResponse = { data: mockBrief, enabled: true }
    mockState.pending = false
    mockState.error = null
  })

  it('renders card layout with SectionCard and SummaryBar for structured (parseable) content', async () => {
    const wrapper = await mountBriefCard({
      briefResponse: {
        data: { ...mockBrief, content: cardLayoutBriefContent },
        enabled: true,
      },
    })
    const html = wrapper.html()
    // Card layout branch renders grid container (not prose fallback)
    expect(html).toContain('grid-cols-1')
    expect(html).toContain('md:grid-cols-2')
    // SectionCard and SummaryBar components are present
    expect(html).toContain('<sectioncard')
    expect(html).toContain('<summarybar')
  })

  it('renders markdown brief content when a succeeded brief is available', async () => {
    const wrapper = await mountBriefCard({
      briefResponse: { data: mockBrief, enabled: true },
    })
    const html = wrapper.html()
    expect(html).toContain('标题')
    expect(html).toContain('<strong>加粗</strong>')
  })

  it('shows the brief date badge in the header', async () => {
    const wrapper = await mountBriefCard({
      briefResponse: { data: mockBrief, enabled: true },
    })
    expect(wrapper.text()).toContain('每日简报')
    expect(wrapper.text()).toContain('2026-07-26')
  })

  it('shows today counts from stats in the footer', async () => {
    const wrapper = await mountBriefCard({
      briefResponse: { data: mockBrief, enabled: true },
    })
    expect(wrapper.text()).toContain('今日共 42 条新闻')
    expect(wrapper.text()).toContain('15 个项目')
    expect(wrapper.text()).toContain('查看完整列表')
  })

  it('shows "unavailable" message when brief data is null', async () => {
    const wrapper = await mountBriefCard({
      briefResponse: { data: null, enabled: true },
    })
    expect(wrapper.text()).toContain('今日简报暂不可用')
    expect(wrapper.text()).not.toContain('每日简报')
  })

  it('shows failed message when brief status is failed', async () => {
    const wrapper = await mountBriefCard({
      briefResponse: {
        data: { ...mockBrief, status: 'failed', error_message: 'LLM timeout' },
        enabled: true,
      },
    })
    expect(wrapper.text()).toContain('今日简报生成失败')
  })

  it('shows generating message when brief status is generating', async () => {
    const wrapper = await mountBriefCard({
      briefResponse: {
        data: { ...mockBrief, status: 'generating' },
        enabled: true,
      },
    })
    expect(wrapper.text()).toContain('简报生成中')
  })

  it('sanitizes malicious markdown/HTML before rendering via v-html', async () => {
    const malicious = [
      '## 正常标题',
      '',
      '<img src=x onerror="alert(1)">',
      '',
      '<script>alert(2)</script>',
      '',
      '[点我](javascript:alert(3))',
    ].join('\n')
    const wrapper = await mountBriefCard({
      briefResponse: {
        data: { ...mockBrief, status: 'succeeded', content: malicious },
        enabled: true,
      },
    })
    const html = wrapper.html()
    // Legitimate markdown still renders...
    expect(html).toContain('正常标题')
    // ...but XSS vectors are stripped by DOMPurify.
    expect(html).not.toContain('<script')
    expect(html).not.toContain('onerror')
    expect(html).not.toContain('javascript:')
  })
})
