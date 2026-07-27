import { describe, it, expect, vi, beforeEach } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import { defineComponent, h, ref } from 'vue'
import type { Brief } from '~/types'

// Mutable state so per-test overrides apply after module import
const mockState = {
  listResponse: { items: [] as Brief[], total: 0, page: 1, page_size: 20 },
  detailResponse: { data: null as Brief | null, enabled: true },
  pending: false,
  error: null as any,
  routePath: '/briefs',
  routeParams: {} as Record<string, string>,
}

vi.mock('nuxt/app', () => ({
  useRuntimeConfig: () => ({
    public: { apiBase: 'http://localhost:8080', useMock: true },
  }),
  useFetch: vi.fn(),
  useAsyncData: vi.fn(async (_key: string, fetcher: () => any) => {
    let value: any = null
    if (!mockState.pending && !mockState.error) {
      value = await fetcher()
    }
    const data = ref(value)
    return {
      data,
      pending: ref(mockState.pending),
      error: ref(mockState.error),
      refresh: vi.fn(async () => {
        data.value = await fetcher()
      }),
    }
  }),
  useRoute: vi.fn(() => ({ path: mockState.routePath, params: mockState.routeParams })),
  useRouter: vi.fn(() => ({ push: vi.fn() })),
}))

vi.mock('~/composables/useBrief', () => ({
  useBrief: () => ({
    getBriefToday: vi.fn(),
    getBriefs: vi.fn(async () => ({ code: 0, message: 'ok', data: mockState.listResponse })),
    getBriefsByDate: vi.fn(async () => ({ code: 0, message: 'ok', data: mockState.detailResponse })),
  }),
}))

const NuxtLinkStub = defineComponent({
  props: ['to'],
  setup(props, { slots }) {
    return () => h('a', { href: typeof props.to === 'string' ? props.to : String(props.to) }, slots.default?.())
  },
})

const globalMountOptions = {
  stubs: {
    NuxtLink: NuxtLinkStub,
    UiPagination: true,
  },
}

const SuspenseWrapper = defineComponent({
  template: '<Suspense><slot /></Suspense>',
})

function makeBrief(overrides: Partial<Brief> = {}): Brief {
  return {
    id: 1,
    date: '2026-07-26',
    content: '## 行业动态\n\n今天有 **重要** 新闻。',
    status: 'succeeded',
    llm_provider: 'deepseek',
    generated_at: '2026-07-26T09:05:00Z',
    created_at: '2026-07-26T09:00:00Z',
    updated_at: '2026-07-26T09:05:00Z',
    ...overrides,
  }
}

async function mountPage(importPath: string) {
  const { default: Page } = await import(importPath)
  const wrapper = mount(SuspenseWrapper, {
    slots: { default: () => h(Page) },
    global: globalMountOptions,
  })
  await flushPromises()
  return wrapper
}

beforeEach(() => {
  vi.resetModules()
  mockState.listResponse = { items: [], total: 0, page: 1, page_size: 20 }
  mockState.detailResponse = { data: null, enabled: true }
  mockState.pending = false
  mockState.error = null
  mockState.routePath = '/briefs'
  mockState.routeParams = {}
})

describe('briefs list page (/briefs)', () => {
  it('renders brief entries linking to their detail pages', async () => {
    mockState.listResponse = {
      items: [
        makeBrief({ id: 1, date: '2026-07-26' }),
        makeBrief({ id: 2, date: '2026-07-25' }),
      ],
      total: 2,
      page: 1,
      page_size: 20,
    }
    const wrapper = await mountPage('~/pages/briefs/index.vue')
    const links = wrapper.findAll('a[href^="/briefs/"]')
    const hrefs = links.map(l => l.attributes('href'))
    expect(hrefs).toContain('/briefs/2026-07-26')
    expect(hrefs).toContain('/briefs/2026-07-25')
  })

  it('shows status badges with the right colors for each status', async () => {
    mockState.listResponse = {
      items: [
        makeBrief({ id: 1, date: '2026-07-26', status: 'succeeded' }),
        makeBrief({ id: 2, date: '2026-07-25', status: 'generating', content: '' }),
        makeBrief({ id: 3, date: '2026-07-24', status: 'failed', content: '' }),
      ],
      total: 3,
      page: 1,
      page_size: 20,
    }
    const wrapper = await mountPage('~/pages/briefs/index.vue')
    const html = wrapper.html()
    expect(html).toContain('bg-green-100')
    expect(html).toContain('bg-blue-100')
    expect(html).toContain('bg-red-100')
    expect(wrapper.text()).toContain('已生成')
    expect(wrapper.text()).toContain('生成中')
    expect(wrapper.text()).toContain('失败')
  })

  it('shows a plain-text summary preview stripped of markdown syntax', async () => {
    mockState.listResponse = {
      items: [makeBrief({ content: '## 行业动态\n\n今天有 **重要** 新闻。' })],
      total: 1,
      page: 1,
      page_size: 20,
    }
    const wrapper = await mountPage('~/pages/briefs/index.vue')
    const text = wrapper.text()
    expect(text).toContain('行业动态')
    expect(text).toContain('重要')
    expect(text).not.toContain('##')
    expect(text).not.toContain('**')
  })

  it('shows an empty state when there are no briefs', async () => {
    mockState.listResponse = { items: [], total: 0, page: 1, page_size: 20 }
    const wrapper = await mountPage('~/pages/briefs/index.vue')
    expect(wrapper.text()).toContain('暂无简报记录')
  })

  it('shows an error message when loading fails', async () => {
    mockState.error = new Error('boom')
    const wrapper = await mountPage('~/pages/briefs/index.vue')
    expect(wrapper.text()).toContain('加载简报列表失败')
  })
})

describe('brief detail page (/briefs/[date])', () => {
  it('renders markdown content for a succeeded brief', async () => {
    mockState.routeParams = { date: '2026-07-26' }
    mockState.detailResponse = { data: makeBrief(), enabled: true }
    const wrapper = await mountPage('~/pages/briefs/[date].vue')
    const html = wrapper.html()
    expect(html).toContain('行业动态')
    expect(html).toContain('<strong>重要</strong>')
    expect(wrapper.text()).toContain('2026-07-26')
  })

  it('shows a generating notice when the brief is still generating', async () => {
    mockState.routeParams = { date: '2026-07-26' }
    mockState.detailResponse = { data: makeBrief({ status: 'generating', content: '' }), enabled: true }
    const wrapper = await mountPage('~/pages/briefs/[date].vue')
    expect(wrapper.text()).toContain('简报正在生成中')
  })

  it('shows the error message when the brief failed', async () => {
    mockState.routeParams = { date: '2026-07-26' }
    mockState.detailResponse = {
      data: makeBrief({ status: 'failed', content: '', error_message: 'LLM timeout' }),
      enabled: true,
    }
    const wrapper = await mountPage('~/pages/briefs/[date].vue')
    expect(wrapper.text()).toContain('简报生成失败')
    expect(wrapper.text()).toContain('LLM timeout')
  })

  it('shows a not-found message when there is no brief for the date', async () => {
    mockState.routeParams = { date: '2020-01-01' }
    mockState.detailResponse = { data: null, enabled: true }
    const wrapper = await mountPage('~/pages/briefs/[date].vue')
    expect(wrapper.text()).toContain('该日期暂无简报')
  })

  it('shows card layout with section cards when brief has structured (parseable) content', async () => {
    mockState.routeParams = { date: '2026-07-26' }
    const structuredContent = [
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
    mockState.detailResponse = {
      data: makeBrief({ content: structuredContent }),
      enabled: true,
    }
    const wrapper = await mountPage('~/pages/briefs/[date].vue')
    const html = wrapper.html()
    // Card layout renders section card components (not prose fallback)
    expect(html).toContain('<sectioncard')
    expect(html).toContain('<summarybar')
    expect(html).not.toContain('prose prose-sm')
  })

  it('sanitizes malicious markdown/HTML before rendering via v-html', async () => {
    mockState.routeParams = { date: '2026-07-26' }
    const malicious = [
      '## 行业动态',
      '',
      '<img src=x onerror="alert(1)">',
      '',
      '<script>alert(2)</script>',
    ].join('\n')
    mockState.detailResponse = { data: makeBrief({ content: malicious }), enabled: true }
    const wrapper = await mountPage('~/pages/briefs/[date].vue')
    const html = wrapper.html()
    expect(html).toContain('行业动态')
    expect(html).not.toContain('<script')
    expect(html).not.toContain('onerror')
  })
})

describe('AppHeader navigation', () => {
  it('includes a 每日简报 nav entry linking to /briefs', async () => {
    mockState.routePath = '/'
    const { default: AppHeader } = await import('~/components/AppHeader.vue')
    const wrapper = mount(AppHeader, { global: globalMountOptions })
    const link = wrapper.findAll('a').find(a => a.attributes('href') === '/briefs')
    expect(link).toBeDefined()
    expect(link!.text()).toContain('每日简报')
  })
})
