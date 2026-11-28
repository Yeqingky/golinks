import type { ReactNode } from 'react'
import { useEffect, useState } from 'react'
import { api, errorMessage, UnauthorizedError } from './api'
import type { CountryRank, LinkRank, Overview, Stats, StatsRange } from './types'
import { Button, Card, ErrorAlert, PageHeader, Spinner } from './components/ui'
import { IcCursor, IcGlobe, IcLink, IcTrend } from './components/icons'
import { countryFlagURL, countryLabel } from './lib/country'
import { formatNumber } from './lib/format'

const ranges: Array<{ value: StatsRange; label: string }> = [
  { value: 'all', label: '全部' },
  { value: '30d', label: '最近 30 天' },
  { value: '7d', label: '最近 7 天' },
  { value: '24h', label: '最近 24 小时' },
]

interface StatsViewProps {
  onUnauthorized: () => void
  onGoSettings: () => void
}

function RankBar({
  label,
  clicks,
  maxClicks,
}: {
  label: ReactNode
  clicks: number
  maxClicks: number
}) {
  const percent = maxClicks > 0 ? Math.max((clicks / maxClicks) * 100, 2) : 0
  return (
    <div>
      <div className="flex items-baseline justify-between gap-3 text-sm">
        <div className="min-w-0">{label}</div>
        <span className="shrink-0 tabular-nums text-muted">{formatNumber(clicks)}</span>
      </div>
      <div className="mt-1.5 h-2 overflow-hidden rounded-full bg-surface-alt">
        <div className="h-full rounded-full bg-brand" style={{ width: `${percent}%` }} />
      </div>
    </div>
  )
}

function LinkRankRow({ rank, maxClicks }: { rank: LinkRank; maxClicks: number }) {
  return (
    <RankBar
      label={
        <div className="flex min-w-0 items-baseline gap-2">
          <span className="shrink-0 font-mono text-xs text-brand">{rank.domain_host}/{rank.code}</span>
          <span className="truncate text-ink">{rank.title}</span>
        </div>
      }
      clicks={rank.clicks}
      maxClicks={maxClicks}
    />
  )
}

function CountryRankRow({ rank, maxClicks }: { rank: CountryRank; maxClicks: number }) {
  const flag = countryFlagURL(rank.code)
  return (
    <RankBar
      label={
        <span className="flex min-w-0 items-center gap-2">
          {flag ? (
            <img src={flag} alt="" className="h-3.5 w-5 shrink-0 rounded-sm" />
          ) : (
            <IcGlobe className="h-4 w-4 shrink-0 text-muted" />
          )}
          <span className="truncate text-ink">{countryLabel(rank.code, rank.name)}</span>
        </span>
      }
      clicks={rank.clicks}
      maxClicks={maxClicks}
    />
  )
}

export function StatsView({ onUnauthorized, onGoSettings }: StatsViewProps) {
  const [overview, setOverview] = useState<Overview | null>(null)
  const [stats, setStats] = useState<Stats | null>(null)
  const [range, setRange] = useState<StatsRange>('30d')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    setError('')
    Promise.all([api.overview(), api.stats(range)])
      .then(([nextOverview, nextStats]) => {
        if (cancelled) {
          return
        }
        setOverview(nextOverview)
        setStats(nextStats)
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
  }, [range, onUnauthorized])

  const maxLinkClicks = stats ? Math.max(...stats.links.map((item) => item.clicks), 1) : 1
  const maxCountryClicks = stats ? Math.max(...stats.countries.map((item) => item.clicks), 1) : 1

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
                  onClick={() => setRange(item.value)}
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

      {!stats && loading ? (
        <div className="flex justify-center py-16">
          <Spinner className="h-5 w-5 text-brand" />
        </div>
      ) : null}

      {stats ? (
        <div className={loading ? 'space-y-4 opacity-60' : 'space-y-4'}>
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
            <Card className="flex items-center gap-3 p-4">
              <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-accent-soft text-brand">
                <IcLink className="h-5 w-5" />
              </span>
              <div className="min-w-0">
                <div className="text-2xl font-semibold tabular-nums text-ink">
                  {overview ? formatNumber(overview.total_links) : '—'}
                </div>
                <div className="text-xs text-muted">短链总数</div>
              </div>
            </Card>
            <Card className="flex items-center gap-3 p-4">
              <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-accent-soft text-brand">
                <IcCursor className="h-5 w-5" />
              </span>
              <div className="min-w-0">
                <div className="text-2xl font-semibold tabular-nums text-ink">
                  {overview ? formatNumber(overview.total_clicks) : '—'}
                </div>
                <div className="text-xs text-muted">累计点击</div>
              </div>
            </Card>
            <Card className="flex items-center gap-3 p-4">
              <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-accent-soft text-brand">
                <IcTrend className="h-5 w-5" />
              </span>
              <div className="min-w-0">
                <div className="text-2xl font-semibold tabular-nums text-ink">
                  {overview ? formatNumber(overview.clicks_7d) : '—'}
                </div>
                <div className="text-xs text-muted">近 7 天点击</div>
              </div>
            </Card>
          </div>

          <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
            <Card className="p-4 sm:p-5">
              <h2 className="mb-4 text-sm font-semibold text-ink">短链访问排行</h2>
              {stats.links.length === 0 ? (
                <p className="py-8 text-center text-sm text-muted">暂无访问数据.</p>
              ) : (
                <div className="space-y-4">
                  {stats.links.map((rank) => (
                    <LinkRankRow key={rank.id} rank={rank} maxClicks={maxLinkClicks} />
                  ))}
                </div>
              )}
            </Card>

            <Card className="p-4 sm:p-5">
              <h2 className="mb-4 text-sm font-semibold text-ink">地区访问排行</h2>
              {!stats.geo_configured ? (
                <div className="flex flex-col items-center gap-2 py-8 text-center">
                  <IcGlobe className="h-7 w-7 text-muted" />
                  <p className="text-sm text-muted">尚未配置 GeoIP 数据库, 请上传 mmdb 文件.</p>
                  <Button variant="secondary" size="sm" onClick={onGoSettings}>
                    前往设置
                  </Button>
                </div>
              ) : stats.countries.length === 0 ? (
                <p className="py-8 text-center text-sm text-muted">暂无地区数据.</p>
              ) : (
                <div className="space-y-4">
                  {stats.countries.map((rank) => (
                    <CountryRankRow key={rank.code} rank={rank} maxClicks={maxCountryClicks} />
                  ))}
                </div>
              )}
            </Card>
          </div>
        </div>
      ) : null}
    </div>
  )
}
