import { describe, it, expect, vi, beforeEach } from 'vitest'
import type { Brief } from '~/types'
import { mockBriefs } from '~/composables/useMockData'

// Mock Nuxt's useRuntimeConfig and useFetch
vi.mock('nuxt/app', () => ({
  useRuntimeConfig: () => ({
    public: {
      apiBase: 'http://localhost:8080',
      useMock: true,
    },
  }),
  useFetch: vi.fn(),
}))

describe('Brief type', () => {
  it('has the expected interface structure', () => {
    // Type validation through mock data verification
    const brief: Brief = {
      id: 1,
      date: '2026-07-25',
      content: 'test content',
      status: 'succeeded',
      created_at: '2026-07-25T00:00:00Z',
      updated_at: '2026-07-25T00:00:00Z',
    }
    expect(brief.id).toBe(1)
    expect(brief.date).toBe('2026-07-25')
    expect(brief.content).toBe('test content')
    expect(brief.status).toBe('succeeded')
  })

  it('allows optional fields on the interface', () => {
    const briefWithOptional: Brief = {
      id: 2,
      date: '2026-07-24',
      content: 'history',
      status: 'failed',
      llm_provider: 'gpt-4o-mini',
      error_message: 'API error',
      generated_at: '2026-07-24T09:00:00Z',
      created_at: '2026-07-24T09:00:00Z',
      updated_at: '2026-07-24T09:00:00Z',
    }
    expect(briefWithOptional.llm_provider).toBe('gpt-4o-mini')
    expect(briefWithOptional.error_message).toBe('API error')
  })
})

describe('Brief mock data', () => {
  it('contains at least one today brief and one history brief', () => {
    const today = new Date().toISOString().split('T')[0]
    const todayBriefs = mockBriefs.filter(b => b.date === today)
    const historyBriefs = mockBriefs.filter(b => b.date !== today)
    expect(todayBriefs.length).toBeGreaterThanOrEqual(1)
    expect(historyBriefs.length).toBeGreaterThanOrEqual(1)
  })

  it('each brief has required fields', () => {
    for (const brief of mockBriefs) {
      expect(brief.id).toBeGreaterThan(0)
      expect(brief.date).toBeTruthy()
      expect(brief.content).toBeTruthy()
      expect(['generating', 'succeeded', 'failed']).toContain(brief.status)
      expect(brief.created_at).toBeTruthy()
      expect(brief.updated_at).toBeTruthy()
    }
  })

  it('has content with numbered markdown links and emoji headers', () => {
    const brief = mockBriefs[0]
    expect(brief.content).toContain('##')
    expect(brief.content).toContain('1. [')
    expect(brief.content).toContain('](https://')
    // Emoji section headers for card layout parsing
    expect(brief.content).toContain('## 💼')
    expect(brief.content).toContain('## 🗣')
    expect(brief.content).toContain('## 📄')
    expect(brief.content).toContain('## ⭐')
  })
})

describe('useBrief composable', () => {
  beforeEach(() => {
    vi.resetModules()
  })

  it('exports getBriefToday, getBriefsByDate, and getBriefs functions', async () => {
    // Import dynamically to ensure fresh mock state
    const { useBrief } = await import('~/composables/useBrief')
    const briefApi = useBrief()
    expect(typeof briefApi.getBriefToday).toBe('function')
    expect(typeof briefApi.getBriefsByDate).toBe('function')
    expect(typeof briefApi.getBriefs).toBe('function')
  })

  it('getBriefToday returns the today brief from mock', async () => {
    const { useBrief } = await import('~/composables/useBrief')
    const briefApi = useBrief()
    const result = await briefApi.getBriefToday()
    expect(result.code).toBe(0)
    expect(result.message).toBe('ok')
    expect(result.data).toHaveProperty('data')
    expect(result.data).toHaveProperty('enabled')
    expect(result.data.enabled).toBe(true)
    if (result.data.data) {
      expect(result.data.data.date).toBe(new Date().toISOString().split('T')[0])
    }
  })

  it('getBriefsByDate returns the correct brief for a valid date', async () => {
    const { useBrief } = await import('~/composables/useBrief')
    const briefApi = useBrief()
    const result = await briefApi.getBriefsByDate('2026-07-24')
    expect(result.code).toBe(0)
    expect(result.data.data).not.toBeNull()
    expect(result.data.data!.date).toBe('2026-07-24')
  })

  it('getBriefsByDate returns null for a date with no brief', async () => {
    const { useBrief } = await import('~/composables/useBrief')
    const briefApi = useBrief()
    const result = await briefApi.getBriefsByDate('2099-01-01')
    expect(result.code).toBe(0)
    expect(result.data.data).toBeNull()
  })

  it('getBriefs returns paginated list of all briefs', async () => {
    const { useBrief } = await import('~/composables/useBrief')
    const briefApi = useBrief()
    const result = await briefApi.getBriefs()
    expect(result.code).toBe(0)
    expect(result.data.items).toHaveLength(mockBriefs.length)
    expect(result.data.total).toBe(mockBriefs.length)
    expect(result.data.page).toBe(1)
    expect(result.data.page_size).toBe(20)
  })

  it('getBriefs supports pagination', async () => {
    const { useBrief } = await import('~/composables/useBrief')
    const briefApi = useBrief()
    const result = await briefApi.getBriefs({ page: 1, page_size: 1 })
    expect(result.code).toBe(0)
    expect(result.data.items).toHaveLength(1)
    expect(result.data.total).toBe(mockBriefs.length)
    expect(result.data.page).toBe(1)
    expect(result.data.page_size).toBe(1)
  })
})
