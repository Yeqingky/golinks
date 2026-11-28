import { useEffect, useState } from 'react'
import { api, errorMessage, UnauthorizedError } from './api'
import type { Domain, Link } from './types'
import type { DialogState } from './dashboardState'
import { Badge, Button, Card, ErrorAlert, Input, PageHeader, Select, Spinner } from './components/ui'
import {
  IcChart,
  IcChevronLeft,
  IcChevronRight,
  IcCopy,
  IcInbox,
  IcPencil,
  IcPlus,
  IcSearch,
  IcTrash,
} from './components/icons'
import { formatDate, formatNumber, linkState, shortURL } from './lib/format'
import { useCopy } from './lib/useCopy'
import { LinkDialog } from './LinkDialog'
import { StatsDialog } from './StatsDialog'
import { DeleteLinkDialog } from './DeleteLinkDialog'

const PER_PAGE = 20

interface LinksViewProps {
  onUnauthorized: () => void
  onManageDomains: () => void
}

const stateLabels = {
  pending: '未开始',
  expired: '已过期',
  limit: '已达上限',
} as const

export function LinksView({ onUnauthorized, onManageDomains }: LinksViewProps) {
  const [links, setLinks] = useState<Link[]>([])
  const [domains, setDomains] = useState<Domain[]>([])
  const [total, setTotal] = useState(0)
  const [page, setPage] = useState(1)
  const [searchInput, setSearchInput] = useState('')
  const [search, setSearch] = useState('')
  const [domainFilter, setDomainFilter] = useState(0)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [refreshKey, setRefreshKey] = useState(0)
  const [dialog, setDialog] = useState<DialogState>(null)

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
    Promise.all([api.listLinks(page, PER_PAGE, search, domainFilter), api.listDomains()])
      .then(([list, nextDomains]) => {
        if (cancelled) {
          return
        }
        setDomains(nextDomains)
        if (list.items.length === 0 && page > 1) {
          setPage(page - 1)
          return
        }
        setLinks(list.items)
        setTotal(list.total)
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
  }, [page, search, domainFilter, refreshKey, onUnauthorized])

  const totalPages = Math.max(1, Math.ceil(total / PER_PAGE))
  const hasDomains = domains.length > 0

  return (
    <div>
      <PageHeader
        title="短链管理"
        action={
          <Button onClick={() => setDialog({ kind: 'create' })} disabled={!hasDomains}>
            <IcPlus className="h-4 w-4" />
            新建短链
          </Button>
        }
      />

      {!hasDomains && !loading ? (
        <div className="mb-5 flex flex-wrap items-center justify-between gap-3 rounded-lg border border-line bg-surface px-4 py-3">
          <p className="text-sm text-muted">尚未配置域名, 请先添加域名.</p>
          <Button variant="secondary" size="sm" onClick={onManageDomains}>
            前往域名管理
          </Button>
        </div>
      ) : null}

      {error ? (
        <div className="mt-4">
          <ErrorAlert>{error}</ErrorAlert>
        </div>
      ) : null}

      <Card className="overflow-hidden">
        <div className="flex flex-col gap-3 border-b border-line px-4 py-3 sm:flex-row sm:items-center sm:justify-between">
          <div className="flex items-center gap-2">
            <h2 className="text-sm font-semibold text-ink">短链列表</h2>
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
                placeholder="搜索标题、目标 URL 或路径"
                aria-label="搜索短链"
                className="pl-9"
              />
            </div>
          </div>
        </div>

        <div className="overflow-x-auto">
          <table className="w-full min-w-[860px] border-collapse text-left">
            <thead>
              <tr className="border-b border-line bg-surface-alt text-xs font-medium text-muted">
                <th className="px-4 py-2.5 font-medium">短链</th>
                <th className="px-4 py-2.5 font-medium">目标</th>
                <th className="px-4 py-2.5 text-right font-medium">点击</th>
                <th className="px-4 py-2.5 font-medium">创建时间</th>
                <th className="px-4 py-2.5 text-right font-medium">操作</th>
              </tr>
            </thead>
            <tbody className={loading && links.length > 0 ? 'opacity-60' : undefined}>
              {loading && links.length === 0 ? (
                <tr>
                  <td colSpan={5} className="px-4 py-16 text-center">
                    <Spinner className="h-5 w-5 text-brand" />
                  </td>
                </tr>
              ) : links.length === 0 ? (
                <tr>
                  <td colSpan={5} className="px-4 py-14">
                    <div className="flex flex-col items-center gap-2 text-center">
                      <IcInbox className="h-7 w-7 text-muted" />
                      <p className="text-sm text-muted">{search ? '没有匹配的短链' : '还没有短链'}</p>
                    </div>
                  </td>
                </tr>
              ) : (
                links.map((link) => (
                  <LinkRow
                    key={link.id}
                    link={link}
                    onStats={() => setDialog({ kind: 'stats', link })}
                    onEdit={() => setDialog({ kind: 'edit', link })}
                    onDelete={() => setDialog({ kind: 'delete', link })}
                  />
                ))
              )}
            </tbody>
          </table>
        </div>

        <div className="flex flex-wrap items-center justify-between gap-3 border-t border-line px-4 py-3 text-xs text-muted">
          <span>共 {formatNumber(total)} 条</span>
          {total > 0 ? (
            <div className="flex items-center gap-2">
              <span>
                第 {page} / {totalPages} 页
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
      </Card>

      {dialog?.kind === 'create' ? (
        <LinkDialog
          mode="create"
          domains={domains}
          onClose={() => setDialog(null)}
          onSaved={(created) => {
            setDialog(null)
            setDomainFilter(created.domain_id)
            setSearchInput('')
            setSearch('')
            setPage(1)
            setRefreshKey((value) => value + 1)
          }}
          onUnauthorized={onUnauthorized}
        />
      ) : null}

      {dialog?.kind === 'edit' ? (
        <LinkDialog
          mode="edit"
          link={dialog.link}
          domains={domains}
          onClose={() => setDialog(null)}
          onSaved={() => {
            setDialog(null)
            setRefreshKey((value) => value + 1)
          }}
          onUnauthorized={onUnauthorized}
        />
      ) : null}

      {dialog?.kind === 'stats' ? (
        <StatsDialog
          link={dialog.link}
          onClose={() => setDialog(null)}
          onUnauthorized={onUnauthorized}
        />
      ) : null}

      {dialog?.kind === 'delete' ? (
        <DeleteLinkDialog
          link={dialog.link}
          onClose={() => setDialog(null)}
          onDeleted={() => {
            setDialog(null)
            setRefreshKey((value) => value + 1)
          }}
          onUnauthorized={onUnauthorized}
        />
      ) : null}
    </div>
  )
}

interface LinkRowProps {
  link: Link
  onStats: () => void
  onEdit: () => void
  onDelete: () => void
}

function LinkRow({ link, onStats, onEdit, onDelete }: LinkRowProps) {
  const { copy } = useCopy()
  const status = linkState(link)
  const label = status === 'active' ? null : stateLabels[status]

  return (
    <tr className="border-b border-line last:border-b-0 hover:bg-surface-alt">
      <td className="px-4 py-3 align-middle">
        <div className="flex flex-col gap-0.5">
          <span className="text-[11px] text-muted">{link.domain_host}</span>
          <div className="flex items-center gap-1">
            <a
              href={`/${link.code}`}
              target="_blank"
              rel="noreferrer"
              className="font-mono text-sm font-medium text-brand hover:underline"
            >
              /{link.code}
            </a>
            <Button
              variant="ghost"
              size="icon"
              className="h-7 w-7"
              aria-label="复制短链"
              title="复制短链"
              onClick={() => void copy(shortURL(link))}
            >
              <IcCopy className="h-3.5 w-3.5" />
            </Button>
            {label ? (
              <Badge tone={status === 'pending' ? 'brand' : 'danger'}>{label}</Badge>
            ) : null}
          </div>
        </div>
      </td>
      <td className="max-w-[380px] px-4 py-3 align-middle">
        <div className="min-w-0">
          <div className="truncate text-sm text-ink">{link.title}</div>
          <div className="truncate text-xs text-muted" title={link.url}>
            {link.url}
          </div>
          {link.tags.length > 0 ? (
            <div className="mt-1 flex flex-wrap gap-1">
              {link.tags.map((tag) => (
                <Badge key={tag}>{tag}</Badge>
              ))}
            </div>
          ) : null}
        </div>
      </td>
      <td className="px-4 py-3 text-right align-middle text-sm tabular-nums text-ink">
        {link.max_clicks === null
          ? formatNumber(link.click_count)
          : `${formatNumber(link.click_count)} / ${formatNumber(link.max_clicks)}`}
      </td>
      <td className="px-4 py-3 align-middle text-sm text-muted">{formatDate(link.created_at)}</td>
      <td className="px-4 py-3 align-middle">
        <div className="flex items-center justify-end gap-0.5">
          <Button
            variant="ghost"
            size="icon"
            aria-label={`查看 /${link.code} 的统计`}
            title="统计"
            onClick={onStats}
          >
            <IcChart className="h-4 w-4" />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            aria-label={`编辑 /${link.code}`}
            title="编辑"
            onClick={onEdit}
          >
            <IcPencil className="h-4 w-4" />
          </Button>
          <Button
            variant="ghost-danger"
            size="icon"
            aria-label={`删除 /${link.code}`}
            title="删除"
            onClick={onDelete}
          >
            <IcTrash className="h-4 w-4" />
          </Button>
        </div>
      </td>
    </tr>
  )
}
