import type { ReactNode } from 'react'
import { useEffect, useState } from 'react'
import { api, errorMessage, UnauthorizedError } from './api'
import type { Domain, RefList, RefRecord } from './types'
import { Button, Card, ErrorAlert, Input, PageHeader, Select, Spinner } from './components/ui'
import { IcChevronLeft, IcChevronRight, IcGlobe, IcInbox, IcSearch } from './components/icons'
import { countryFlagURL } from './lib/country'
import { formatDateTime, formatNumber } from './lib/format'

const PER_PAGE = 50

interface ReferersViewProps {
  onUnauthorized: () => void
}

function refererHost(referer: string): string {
  try {
    return new URL(referer).hostname || referer
  } catch {
    return referer
  }
}

function CountryCell({ ref }: { ref: RefRecord }) {
  const flag = countryFlagURL(ref.flag_code)
  return (
    <span className="flex min-w-0 items-center gap-1.5">
      {flag ? (
        <img src={flag} alt="" className="h-3.5 w-5 shrink-0 rounded-sm" />
      ) : (
        <IcGlobe className="h-4 w-4 shrink-0 text-muted" />
      )}
      <span className="truncate">{ref.country_name || ref.country_code || '未知'}</span>
    </span>
  )
}

function RefRow({ ref }: { ref: RefRecord }) {
  return (
    <tr className="border-b border-line last:border-b-0 hover:bg-surface-alt">
      <td className="px-4 py-2.5 align-middle text-xs">
        <span className="font-mono text-brand">
          {ref.domain_host}/{ref.code}
        </span>
      </td>
      <td className="max-w-[320px] px-4 py-2.5 align-middle">
        <div className="min-w-0">
          <div className="truncate text-sm text-ink">{refererHost(ref.referer)}</div>
          <div className="truncate text-xs text-muted" title={ref.referer}>
            {ref.referer}
          </div>
        </div>
      </td>
      <td className="max-w-[160px] px-4 py-2.5 align-middle text-sm text-ink">
        <CountryCell ref={ref} />
      </td>
      <td className="px-4 py-2.5 align-middle font-mono text-xs text-muted">{ref.ip || '—'}</td>
      <td className="whitespace-nowrap px-4 py-2.5 align-middle text-xs text-muted">
        {formatDateTime(ref.clicked_at)}
      </td>
    </tr>
  )
}

function EmptyRow({ children }: { children: ReactNode }) {
  return (
    <tr>
      <td colSpan={5} className="px-4 py-14">
        <div className="flex flex-col items-center gap-2 text-center">
          <IcInbox className="h-7 w-7 text-muted" />
          <p className="text-sm text-muted">{children}</p>
        </div>
      </td>
    </tr>
  )
}

export function ReferersView({ onUnauthorized }: ReferersViewProps) {
  const [refList, setRefList] = useState<RefList | null>(null)
  const [domains, setDomains] = useState<Domain[]>([])
  const [page, setPage] = useState(1)
  const [searchInput, setSearchInput] = useState('')
  const [search, setSearch] = useState('')
  const [domainFilter, setDomainFilter] = useState(0)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    const timer = window.setTimeout(() => {
      const next = searchInput.trim()
      if (next !== search) {
        setSearch(next)
        setPage(1)
      }
    }, 300)
    return () => window.clearTimeout(timer)
  }, [searchInput, search])

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    setError('')
    Promise.all([
      api.refs(page, PER_PAGE, search, domainFilter),
      api.listDomains(),
    ])
      .then(([next, nextDomains]) => {
        if (cancelled) {
          return
        }
        setDomains(nextDomains)
        if (next.items.length === 0 && page > 1) {
          setPage(page - 1)
          return
        }
        setRefList(next)
      })
      .catch((err) => {
        if (cancelled) {
          return
        }
        if (err instanceof UnauthorizedError) {
          onUnauthorized()
          return
        }
        setError(errorMessage(err))
      })
      .finally(() => {
        if (!cancelled) {
          setLoading(false)
        }
      })
    return () => {
      cancelled = true
    }
  }, [page, search, domainFilter, onUnauthorized])

  const totalPages = refList ? Math.max(1, Math.ceil(refList.total / refList.per_page)) : 1
  const refs = refList?.items ?? []
  const hasFilter = Boolean(search || domainFilter)

  return (
    <div>
      <PageHeader title="请求来源" />

      {error ? (
        <div className="mb-4">
          <ErrorAlert>{error}</ErrorAlert>
        </div>
      ) : null}

      <Card className="overflow-hidden">
        <div className="flex flex-col gap-3 border-b border-line px-4 py-3 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex items-center gap-2">
            <h2 className="text-sm font-semibold text-ink">来源列表</h2>
            {loading ? <Spinner className="h-3.5 w-3.5 text-muted" /> : null}
          </div>
          <div className="flex w-full flex-col gap-2 sm:w-auto sm:flex-row sm:items-center">
            <Select
              aria-label="筛选域名"
              value={String(domainFilter)}
              onChange={(event) => {
                setDomainFilter(Number(event.target.value))
                setPage(1)
              }}
              className="sm:w-44"
            >
              <option value="0">全部域名</option>
              {domains.map((domain) => (
                <option key={domain.id} value={String(domain.id)}>
                  {domain.host}
                </option>
              ))}
            </Select>
            <div className="relative w-full sm:w-72">
              <IcSearch className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted" />
              <Input
                type="search"
                value={searchInput}
                onChange={(event) => setSearchInput(event.target.value)}
                placeholder="搜索来源、IP、地区或短链"
                aria-label="搜索请求来源"
                className="pl-9"
              />
            </div>
          </div>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full min-w-[760px] border-collapse text-left">
            <thead>
              <tr className="border-b border-line bg-surface-alt text-xs font-medium text-muted">
                <th className="px-4 py-2.5 font-medium">短链</th>
                <th className="px-4 py-2.5 font-medium">来源</th>
                <th className="px-4 py-2.5 font-medium">地区</th>
                <th className="px-4 py-2.5 font-medium">IP</th>
                <th className="px-4 py-2.5 font-medium">时间</th>
              </tr>
            </thead>
            <tbody className={loading && refs.length > 0 ? 'opacity-60' : undefined}>
              {!refList && loading ? (
                <tr>
                  <td colSpan={5} className="px-4 py-16 text-center">
                    <Spinner className="h-5 w-5 text-brand" />
                  </td>
                </tr>
              ) : refList && refList.items.length === 0 ? (
                <EmptyRow>{hasFilter ? '没有匹配的请求来源.' : '暂无请求来源.'}</EmptyRow>
              ) : (
                refs.map((ref) => <RefRow key={ref.id} ref={ref} />)
              )}
            </tbody>
          </table>
        </div>
      </Card>

      {refList ? (
        <div className="mt-3 flex flex-wrap items-center justify-between gap-3 px-1 text-xs text-muted">
          <span>共 {formatNumber(refList.total)} 条</span>
          {refList.total > 0 ? (
            <div className="flex items-center gap-2">
              <span>
                第 {refList.page} / {totalPages} 页
              </span>
              <Button
                variant="secondary"
                size="sm"
                onClick={() => setPage((value) => Math.max(1, value - 1))}
                disabled={page <= 1 || loading}
              >
                <IcChevronLeft className="h-3.5 w-3.5" />
                上一页
              </Button>
              <Button
                variant="secondary"
                size="sm"
                onClick={() => setPage((value) => Math.min(totalPages, value + 1))}
                disabled={page >= totalPages || loading}
              >
                下一页
                <IcChevronRight className="h-3.5 w-3.5" />
              </Button>
            </div>
          ) : null}
        </div>
      ) : null}
    </div>
  )
}
