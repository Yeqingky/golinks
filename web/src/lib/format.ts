import type { Link } from '../types'

const numberFormatter = new Intl.NumberFormat('zh-CN')

export function formatNumber(value: number): string {
  return numberFormatter.format(value)
}

export function formatDateTime(iso: string | null): string {
  if (!iso) {
    return '永久'
  }
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) {
    return '—'
  }
  return new Intl.DateTimeFormat('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  }).format(date)
}

export function formatDate(iso: string): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) {
    return '—'
  }
  return new Intl.DateTimeFormat('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).format(date)
}

function pad(value: number): string {
  return String(value).padStart(2, '0')
}

export function toDatetimeLocal(iso: string | null): string {
  if (!iso) {
    return ''
  }
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) {
    return ''
  }
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}T${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`
}

export function fromDatetimeLocal(value: string): string | null {
  if (!value) {
    return null
  }
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    return null
  }
  return date.toISOString()
}

export type LinkState = 'active' | 'pending' | 'expired' | 'limit'

export function linkState(link: Link): LinkState {
  const now = Date.now()
  if (link.starts_at) {
    const starts = new Date(link.starts_at).getTime()
    if (Number.isFinite(starts) && starts > now) {
      return 'pending'
    }
  }
  if (link.expires_at) {
    const expires = new Date(link.expires_at).getTime()
    if (Number.isFinite(expires) && expires <= now) {
      return 'expired'
    }
  }
  if (link.max_clicks !== null && link.click_count >= link.max_clicks) {
    return 'limit'
  }
  return 'active'
}

export function shortURL(link: Link): string {
  const scheme = window.location.protocol === 'https:' ? 'https' : 'http'
  return `${scheme}://${link.domain_host}/${link.code}`
}

export function shortDay(date: string): string {
  return date.slice(5)
}
