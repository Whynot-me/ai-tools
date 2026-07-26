import { useRuntimeConfig, useFetch } from 'nuxt/app'
import type { ApiResponse, Article, PaginatedData, Project, Stats } from '~/types'
import { mockArticles, mockProjects, mockLanguages, mockStats } from './useMockData'

export function useApi() {
  const config = useRuntimeConfig()
  const useMock = String(config.public.useMock) !== 'false'
  const apiBase = config.public.apiBase

  function delay(ms: number) {
    return new Promise(resolve => setTimeout(resolve, ms))
  }

  // --- News ---

  async function getNews(params: { page?: number; page_size?: number; source?: string } = {}): Promise<ApiResponse<PaginatedData<Article>>> {
    if (useMock) {
      await delay(300)
      let items = [...mockArticles]
      if (params.source) {
        items = items.filter(a => a.source === params.source)
      }
      const page = params.page || 1
      const pageSize = params.page_size || 20
      const start = (page - 1) * pageSize
      const paginated = items.slice(start, start + pageSize)
      return { code: 0, message: 'ok', data: { items: paginated, total: items.length, page, page_size: pageSize } }
    }
    const query = new URLSearchParams()
    if (params.page) query.set('page', String(params.page))
    if (params.page_size) query.set('page_size', String(params.page_size))
    if (params.source) query.set('source', params.source)
    const { data } = await useFetch<ApiResponse<PaginatedData<Article>>>(`${apiBase}/api/v1/news?${query}`)
    return data.value!
  }

  async function getNewsDetail(id: number): Promise<ApiResponse<Article>> {
    if (useMock) {
      await delay(200)
      const article = mockArticles.find(a => a.id === id)
      if (!article) throw new Error('Article not found')
      return { code: 0, message: 'ok', data: article }
    }
    const { data } = await useFetch<ApiResponse<Article>>(`${apiBase}/api/v1/news/${id}`)
    return data.value!
  }

  // --- Projects ---

  async function getProjects(params: { page?: number; page_size?: number; language?: string; date?: string } = {}): Promise<ApiResponse<PaginatedData<Project>>> {
    if (useMock) {
      await delay(300)
      let items = [...mockProjects]
      if (params.language) {
        items = items.filter(p => p.language === params.language)
      }
      const page = params.page || 1
      const pageSize = params.page_size || 20
      const start = (page - 1) * pageSize
      const paginated = items.slice(start, start + pageSize)
      return { code: 0, message: 'ok', data: { items: paginated, total: items.length, page, page_size: pageSize } }
    }
    const query = new URLSearchParams()
    if (params.page) query.set('page', String(params.page))
    if (params.page_size) query.set('page_size', String(params.page_size))
    if (params.language) query.set('language', params.language)
    if (params.date) query.set('date', params.date)
    const { data } = await useFetch<ApiResponse<PaginatedData<Project>>>(`${apiBase}/api/v1/projects?${query}`)
    return data.value!
  }

  async function getProjectDetail(id: number): Promise<ApiResponse<Project>> {
    if (useMock) {
      await delay(200)
      const proj = mockProjects.find(p => p.id === id)
      if (!proj) throw new Error('Project not found')
      return { code: 0, message: 'ok', data: proj }
    }
    const { data } = await useFetch<ApiResponse<Project>>(`${apiBase}/api/v1/projects/${id}`)
    return data.value!
  }

  // --- Languages ---

  async function getLanguages(): Promise<ApiResponse<string[]>> {
    if (useMock) {
      await delay(100)
      return { code: 0, message: 'ok', data: mockLanguages }
    }
    const { data } = await useFetch<ApiResponse<string[]>>(`${apiBase}/api/v1/languages`)
    return data.value!
  }

  // --- Stats ---

  async function getStats(): Promise<ApiResponse<Stats>> {
    if (useMock) {
      await delay(200)
      return { code: 0, message: 'ok', data: mockStats }
    }
    const { data } = await useFetch<ApiResponse<Stats>>(`${apiBase}/api/v1/stats`)
    return data.value!
  }

  return {
    getNews,
    getNewsDetail,
    getProjects,
    getProjectDetail,
    getLanguages,
    getStats,
  }
}
