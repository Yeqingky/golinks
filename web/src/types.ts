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

export interface Overview {
  total_links: number
  total_clicks: number
  clicks_7d: number
}

export interface DailyCount {
  date: string
  clicks: number
}

export interface RefererCount {
  referer: string
  clicks: number
}

export interface LinkStats {
  link: Link
  days: number
  daily: DailyCount[]
  referers: RefererCount[]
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
  record_orphans: boolean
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

export type StatsRange = 'all' | '30d' | '7d' | '24h'

export interface LinkRank {
  id: number
  code: string
  title: string
  domain_host: string
  clicks: number
}

export interface CountryRank {
  code: string
  name: string
  clicks: number
}

export interface Stats {
  range: StatsRange
  links: LinkRank[]
  countries: CountryRank[]
  geo_configured: boolean
}

export interface GeoStatus {
  configured: boolean
  filename: string
  uploaded_at: string | null
}
