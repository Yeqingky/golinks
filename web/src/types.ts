export interface Link {
  id: number
  domain_id: number
  domain_host: string
  code: string
  url: string
  title: string
  tags: string[]
  starts_at: string | null
  expires_at: string | null
  max_clicks: number | null
  redirect_status: number | null
  forward_query: boolean
  allow_indexing: boolean
  click_count: number
  created_at: string
  updated_at: string
}

export interface LinkList {
  items: Link[]
  total: number
  page: number
  per_page: number
}

export interface Account {
  username: string
}

export interface SetupStatus {
  required: boolean
}

export interface Domain {
  id: number
  host: string
  base_url: string
  not_found_url: string
  invalid_url: string
  link_count: number
  created_at: string
  updated_at: string
}

export interface DomainInput {
  host: string
  base_url: string
  not_found_url: string
  invalid_url: string
}

export interface AppSettings {
  ip_source: string
  code_min_length: number
  code_max_length: number
  code_digits: boolean
  code_uppercase: boolean
  code_lowercase: boolean
  code_filter: string
  default_redirect_status: number
  redis_max_memory_mb: number
}

export interface IPSource {
  source: string
  ip: string
}

interface LinkInput {
  url: string
  title: string
  tags: string[]
  starts_at: string | null
  expires_at: string | null
  max_clicks: number | null
  redirect_status: number | null
  forward_query: boolean
  allow_indexing: boolean
}

export interface CreateLinkInput extends LinkInput {
  domain_id: number
  code?: string
}

export type UpdateLinkInput = LinkInput

export type StatsRange = 'all' | '1y' | '30d' | '7d' | '24h'

export interface RefRecord {
  id: number
  link_id: number
  domain_host: string
  code: string
  referer: string
  ip: string
  country_code: string
  country_name: string
  flag_code: string
  clicked_at: string
}

export interface Stats {
  range: StatsRange
  page: number
  per_page: number
  total: number
  items: RefRecord[]
}
