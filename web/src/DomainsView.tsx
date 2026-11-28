import { useEffect, useState } from 'react'
import { api, errorMessage, UnauthorizedError } from './api'
import type { Domain } from './types'
import { Button, Card, ErrorAlert, PageHeader, Spinner } from './components/ui'
import { IcGlobe, IcPencil, IcPlus, IcTrash } from './components/icons'
import { DomainDialog } from './DomainDialog'
import { DeleteDomainDialog } from './DeleteDomainDialog'

interface DomainsViewProps {
  onUnauthorized: () => void
}

function RuleLine({ label, target }: { label: string; target: string }) {
  return (
    <div className="flex gap-1 text-xs">
      <span className="shrink-0 text-muted">{label}:</span>
      {target ? (
        <span className="truncate text-ink" title={target}>
          {target}
        </span>
      ) : (
        <span className="text-muted">未配置</span>
      )}
    </div>
  )
}

export function DomainsView({ onUnauthorized }: DomainsViewProps) {
  const [domains, setDomains] = useState<Domain[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [refreshKey, setRefreshKey] = useState(0)
  const [dialog, setDialog] = useState<
    { kind: 'create' } | { kind: 'edit'; domain: Domain } | { kind: 'delete'; domain: Domain } | null
  >(null)

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    setError('')
    api
      .listDomains()
      .then((nextDomains) => {
        if (!cancelled) {
          setDomains(nextDomains)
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
  }, [refreshKey, onUnauthorized])

  return (
    <div>
      <PageHeader
        title="域名管理"
        action={
          <Button onClick={() => setDialog({ kind: 'create' })}>
            <IcPlus className="h-4 w-4" />
            添加域名
          </Button>
        }
      />

      {error ? (
        <div className="mb-4">
          <ErrorAlert>{error}</ErrorAlert>
        </div>
      ) : null}

      <Card className="overflow-hidden">
        {loading && domains.length === 0 ? (
          <div className="flex justify-center py-16">
            <Spinner className="h-5 w-5 text-brand" />
          </div>
        ) : domains.length === 0 ? (
          <div className="flex flex-col items-center gap-2 px-4 py-14 text-center">
            <IcGlobe className="h-7 w-7 text-muted" />
            <p className="text-sm text-muted">还没有域名</p>
          </div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full min-w-[760px] border-collapse text-left">
              <thead>
                <tr className="border-b border-line bg-surface-alt text-xs font-medium text-muted">
                  <th className="px-4 py-2.5 font-medium">域名</th>
                  <th className="px-4 py-2.5 text-right font-medium">短链数</th>
                  <th className="px-4 py-2.5 font-medium">重定向规则</th>
                  <th className="px-4 py-2.5 text-right font-medium">操作</th>
                </tr>
              </thead>
              <tbody>
                {domains.map((domain) => (
                  <tr
                    key={domain.id}
                    className="border-b border-line last:border-b-0 hover:bg-surface-alt"
                  >
                    <td className="px-4 py-3 align-middle">
                      <span className="text-sm font-medium text-ink">{domain.host}</span>
                    </td>
                    <td className="px-4 py-3 text-right align-middle text-sm tabular-nums text-ink">
                      {domain.link_count}
                    </td>
                    <td className="max-w-[420px] px-4 py-3 align-middle">
                      <div className="space-y-0.5">
                        <RuleLine label="基础" target={domain.base_url} />
                        <RuleLine label="404" target={domain.not_found_url} />
                        <RuleLine label="无效短链" target={domain.invalid_url} />
                      </div>
                    </td>
                    <td className="px-4 py-3 align-middle">
                      <div className="flex items-center justify-end gap-0.5">
                        <Button
                          variant="ghost"
                          size="icon"
                          aria-label={`编辑 ${domain.host}`}
                          title="编辑"
                          onClick={() => setDialog({ kind: 'edit', domain })}
                        >
                          <IcPencil className="h-4 w-4" />
                        </Button>
                        <Button
                          variant="ghost-danger"
                          size="icon"
                          aria-label={`删除 ${domain.host}`}
                          title="删除"
                          onClick={() => setDialog({ kind: 'delete', domain })}
                        >
                          <IcTrash className="h-4 w-4" />
                        </Button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </Card>

      {dialog?.kind === 'create' ? (
        <DomainDialog
          onClose={() => setDialog(null)}
          onSaved={() => {
            setDialog(null)
            setRefreshKey((value) => value + 1)
          }}
          onUnauthorized={onUnauthorized}
        />
      ) : null}

      {dialog?.kind === 'edit' ? (
        <DomainDialog
          domain={dialog.domain}
          onClose={() => setDialog(null)}
          onSaved={() => {
            setDialog(null)
            setRefreshKey((value) => value + 1)
          }}
          onUnauthorized={onUnauthorized}
        />
      ) : null}

      {dialog?.kind === 'delete' ? (
        <DeleteDomainDialog
          domain={dialog.domain}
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
