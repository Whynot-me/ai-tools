import { useRuntimeConfig, useFetch } from 'nuxt/app'
import type { ApiResponse, Brief } from '~/types'
import { mockBriefs } from './useMockData'

export function useBrief() {
  const config = useRuntimeConfig()
  const useMock = String(config.public.useMock) !== 'false'
  const apiBase = config.public.apiBase

  function delay(ms: number) {
    return new Promise(resolve => setTimeout(resolve, ms))
  }

  async function getBriefToday(): Promise<ApiResponse<{ data: Brief | null; enabled: boolean }>> {
    if (useMock) {
      await delay(200)
      const today = new Date().toISOString().split('T')[0]
      const brief = mockBriefs.find(b => b.date === today) || null
      return { code: 0, message: 'ok', data: { data: brief, enabled: true } }
    }
    const { data } = await useFetch<ApiResponse<{ data: Brief | null; enabled: boolean }>>(`${apiBase}/api/v1/briefs/today`)
    return data.value!
  }

  async function getBriefsByDate(date: string): Promise<ApiResponse<{ data: Brief | null; enabled: boolean }>> {
    if (useMock) {
      await delay(200)
      const brief = mockBriefs.find(b => b.date === date) || null
      return { code: 0, message: 'ok', data: { data: brief, enabled: true } }
    }
    const { data } = await useFetch<ApiResponse<{ data: Brief | null; enabled: boolean }>>(`${apiBase}/api/v1/briefs?date=${date}`)
    return data.value!
  }

  async function getBriefs(params: { page?: number; page_size?: number } = {}): Promise<ApiResponse<{ items: Brief[]; total: number; page: number; page_size: number }>> {
    if (useMock) {
      await delay(300)
      const page = params.page || 1
      const pageSize = params.page_size || 20
      const start = (page - 1) * pageSize
      const items = mockBriefs.slice(start, start + pageSize)
      return { code: 0, message: 'ok', data: { items, total: mockBriefs.length, page, page_size: pageSize } }
    }
    const query = new URLSearchParams()
    if (params.page) query.set('page', String(params.page))
    if (params.page_size) query.set('page_size', String(params.page_size))
    const { data } = await useFetch<ApiResponse<{ items: Brief[]; total: number; page: number; page_size: number }>>(`${apiBase}/api/v1/briefs?${query}`)
    return data.value!
  }

  return { getBriefToday, getBriefsByDate, getBriefs }
}
