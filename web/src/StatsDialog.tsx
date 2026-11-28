import { useEffect, useState } from 'react'
import { api, errorMessage, UnauthorizedError } from './api'
import type { Link, LinkStats } from './types'
import { Button, ErrorAlert, Modal, Spinner } from './components/ui'
import { formatDate, formatDateTime, formatNumber, shortDay } from './lib/format'

interface StatsDialogProps {
  link: Link
  onClose: () => void
  onUnauthorized: () => void
}

function refererHost(referer: string): string {
  if (!referer) {
    return '直接访问'
  }
  try {
    return new URL(referer).hostname
  } catch {
    return referer
  }
}

export function StatsDialog({ link, onClose, onUnauthorized }: StatsDialogProps) {
  const [stats, setStats] = useState<LinkStats | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [reloadKey, setReloadKey] = useState(0)

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    setError('')
    api
      .linkStats(link.id)
      .then((data) => {
        if (!cancelled) {
          setStats(data)
        }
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
  }, [link.id, reloadKey, onUnauthorized])

  const maxClicks = stats ? Math.max(...stats.daily.map((day) => day.clicks), 1) : 1
  const periodClicks = stats ? stats.daily.reduce((sum, day) => sum + day.clicks, 0) : 0

  return (
    <Modal open title="短链统计" onClose={onClose} maxWidth="max-w-2xl">
      {loading && !stats ? (
        <div className="flex justify-center py-12">
          <Spinner className="h-5 w-5 text-brand" />
        </div>
      ) : null}

      {error ? (
        <div className="space-y-3">
          <ErrorAlert>{error}</ErrorAlert>
          <Button variant="secondary" size="sm" onClick={() => setReloadKey((value) => value + 1)}>
            重试
          </Button>
        </div>
      ) : null}

      {stats ? (
        <div className="space-y-5">
          <div className="flex flex-wrap items-baseline gap-x-2 gap-y-1">
            <a
              href={`/${stats.link.code}`}
              target="_blank"
              rel="noreferrer"
              className="font-mono text-sm font-medium text-brand hover:underline"
            >
              /{stats.link.code}
            </a>
            {stats.link.title ? <span className="text-sm text-ink">{stats.link.title}</span> : null}
            <span className="truncate text-xs text-muted" title={stats.link.url}>
              {stats.link.url}
            </span>
          </div>

          <div className="grid grid-cols-1 divide-y divide-line rounded-md border border-line bg-surface-alt sm:grid-cols-3 sm:divide-x sm:divide-y-0">
            <div className="px-4 py-3">
              <div className="text-xs text-muted">总点击</div>
              <div className="mt-1 text-lg font-semibold tabular-nums text-ink">
                {formatNumber(stats.link.click_count)}
              </div>
            </div>
            <div className="px-4 py-3">
              <div className="text-xs text-muted">创建时间</div>
              <div className="mt-1 truncate text-sm text-ink">{formatDate(stats.link.created_at)}</div>
            </div>
            <div className="px-4 py-3">
              <div className="text-xs text-muted">过期时间</div>
              <div className="mt-1 truncate text-sm text-ink">
                {formatDateTime(stats.link.expires_at)}
              </div>
            </div>
          </div>

          <div>
            <div className="mb-3 flex items-baseline justify-between gap-2">
              <h3 className="text-sm font-medium text-ink">近 {stats.days} 天点击</h3>
              <span className="text-xs text-muted">共 {formatNumber(periodClicks)} 次</span>
            </div>
            <div className="px-1">
              <div className="flex h-36 items-end gap-1">
                {stats.daily.map((day) => {
                  const height = day.clicks === 0 ? '2px' : `${Math.max((day.clicks / maxClicks) * 100, 4)}%`
                  return (
                    <div
                      key={day.date}
                      className="group relative flex h-full flex-1 items-end"
                      title={`${day.date}：${formatNumber(day.clicks)} 次点击`}
                    >
                      <div
                        className={
                          day.clicks === 0
                            ? 'w-full rounded-t-sm bg-line'
                            : 'w-full rounded-t-sm bg-brand transition-colors group-hover:bg-brand-strong'
                        }
                        style={{ height }}
                      />
                    </div>
                  )
                })}
              </div>
              {stats.daily.length > 0 ? (
                <div className="mt-2 flex justify-between text-[11px] text-muted">
                  <span>{shortDay(stats.daily[0].date)}</span>
                  <span>{shortDay(stats.daily[stats.daily.length - 1].date)}</span>
                </div>
              ) : null}
            </div>
          </div>

          <div className="border-t border-line pt-4">
            <h3 className="mb-2 text-sm font-medium text-ink">访问来源</h3>
            {stats.referers.length === 0 ? (
              <p className="text-sm text-muted">暂无来源数据。</p>
            ) : (
              <ul className="divide-y divide-line">
                {stats.referers.map((referer) => (
                  <li
                    key={referer.referer}
                    className="flex items-center justify-between gap-4 py-2 text-sm"
                  >
                    <span className="truncate text-ink" title={referer.referer || '直接访问'}>
                      {refererHost(referer.referer)}
                    </span>
                    <span className="shrink-0 tabular-nums text-muted">{formatNumber(referer.clicks)}</span>
                  </li>
                ))}
              </ul>
            )}
          </div>
        </div>
      ) : null}
    </Modal>
  )
}
