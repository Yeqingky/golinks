import type { ReactNode } from 'react'
import { useEffect, useState } from 'react'
import { api, errorMessage, UnauthorizedError } from './api'
import type { RefRecord, Stats, StatsRange } from './types'
import { Button, Card, ErrorAlert, PageHeader, Spinner } from './components/ui'
import { IcChevronLeft, IcChevronRight, IcGlobe, IcInbox } from './components/icons'
import { countryFlagURL } from './lib/country'
import { formatDateTime, formatNumber } from './lib/format'

const PER_PAGE = 50

const ranges: Array<{ value: StatsRange; label: string }> = [
  { value: 'all', label: '全部' },
  { value: '1y', label: '最近 1 年' },
  { value: '30d', label: '最近 30 天' },
  { value: '7d', label: '最近 7 天' },
  { value: '24h', label: '最近 24 小时' },
]

interface StatsViewProps {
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

export function StatsView({ onUnauthorized }: StatsViewProps) {
  const [stats, setStats] = useState<Stats | null>(null)
  const [range, setRange] = useState<StatsRange>('24h')
  const [page, setPage] = useState(1)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    setError('')
    api
      .stats(range, page, PER_PAGE)
      .then((next) => {
        if (cancelled) {
          return
        }
        if (next.items.length === 0 && page > 1) {
          setPage(page - 1)
          return
        }
        setStats(next)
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
  }, [range, page, onUnauthorized])

  const totalPages = stats ? Math.max(1, Math.ceil(stats.total / stats.per_page)) : 1
  const refs = stats?.items ?? []

  return (
    <div>
      <PageHeader
        title="统计"
        action={
          <div className="flex items-center gap-2">
            {loading ? <Spinner className="h-3.5 w-3.5 text-muted" /> : null}
            <div
              role="group"
              aria-label="统计范围"
              className="flex flex-wrap rounded-md border border-line bg-surface p-0.5"
            >
              {ranges.map((item) => (
                <button
                  key={item.value}
                  type="button"
                  aria-pressed={range === item.value}
                  onClick={() => {
                    setRange(item.value)
                    setPage(1)
                  }}
                  className={
                    range === item.value
                      ? 'rounded bg-brand px-2.5 py-1 text-xs font-medium text-white shadow-sm'
                      : 'rounded px-2.5 py-1 text-xs text-muted transition-colors hover:text-ink'
                  }
                >
                  {item.label}
                </button>
              ))}
            </div>
          </div>
        }
      />

      {error ? (
        <div className="mb-4">
          <ErrorAlert>{error}</ErrorAlert>
        </div>
      ) : null}

      <Card className="overflow-hidden">
        <div className="overflow-x-auto">
          <table className="w-full min-w-[760px] border-collapse text-left">
            <thead>
              <tr className="border-b border-line bg-surface-alt text-xs font-medium text-muted">
                <th className="px-4 py-2.5 font-medium">短链</th>
                <th className="px-4 py-2.5 font-medium">ref</th>
                <th className="px-4 py-2.5 font-medium">地区</th>
                <th className="px-4 py-2.5 font-medium">IP</th>
                <th className="px-4 py-2.5 font-medium">时间</th>
              </tr>
            </thead>
            <tbody className={loading && refs.length > 0 ? 'opacity-60' : undefined}>
              {!stats && loading ? (
                <tr>
                  <td colSpan={5} className="px-4 py-16 text-center">
                    <Spinner className="h-5 w-5 text-brand" />
                  </td>
                </tr>
              ) : stats && stats.items.length === 0 ? (
                <EmptyRow>暂无 ref 数据.</EmptyRow>
              ) : (
                refs.map((ref) => <RefRow key={ref.id} ref={ref} />)
              )}
            </tbody>
          </table>
        </div>
      </Card>

      {stats ? (
        <div className="mt-3 flex flex-wrap items-center justify-between gap-3 px-1 text-xs text-muted">
          <span>共 {formatNumber(stats.total)} 条</span>
          {stats.total > 0 ? (
            <div className="flex items-center gap-2">
              <span>
                第 {stats.page} / {totalPages} 页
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
