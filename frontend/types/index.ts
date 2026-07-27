export interface Article {
  id: number
  title: string
  summary: string
  source: string
  source_name: string
  url: string
  published_at: string
}

export interface Project {
  id: number
  name: string
  description: string
  url: string
  language: string
  stars: number
  stars_today: number
  forks: number
  topics: string[]
  collected_at: string
}

export interface Stats {
  today_news_count: number
  today_projects_count: number
  total_news_count: number
  last_collect_time: string | null
  last_collect_status: string | null
  last_collect_run_id: number | null
  failed_sources: string[]
  disabled_sources: string[]
}

export interface PaginatedData<T> {
  items: T[]
  total: number
  page: number
  page_size: number
}

export interface ApiResponse<T> {
  code: number
  message: string
  data: T
}

export interface Brief {
  id: number
  date: string
  content: string
  status: 'generating' | 'succeeded' | 'failed'
  llm_provider?: string
  error_message?: string
  generated_at?: string
  created_at: string
  updated_at: string
}

export interface BriefSection {
  type: 'news' | 'hackernews' | 'arxiv' | 'github'
  emoji: string
  title: string
  items: BriefItem[]
}

export interface BriefItem {
  index: number
  title: string
  url: string
  summary: string
}
