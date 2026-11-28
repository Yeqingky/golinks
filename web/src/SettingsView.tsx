import { useEffect, useId, useState } from 'react'
import type { FormEvent } from 'react'
import { api, errorMessage, UnauthorizedError } from './api'
import type { AppSettings, GeoStatus, IPSource } from './types'
import {
  Button,
  Card,
  CheckboxField,
  ErrorAlert,
  Input,
  Label,
  PageHeader,
  Select,
  Spinner,
} from './components/ui'
import { useToast } from './components/toast'
import { formatDateTime } from './lib/format'

interface SettingsForm {
  ipSource: string
  codeMinLength: string
  codeMaxLength: string
  codeDigits: boolean
  codeUppercase: boolean
  codeLowercase: boolean
  codeFilter: string
  recordOrphans: boolean
  defaultRedirectStatus: number
  redisMaxMemory: string
}

const commonSources = [
  'HTTP_X_FORWARDED_FOR',
  'HTTP_X_REAL_IP',
  'HTTP_CF_CONNECTING_IP',
  'REMOTE_ADDR',
]

const redirectStatuses = [301, 302, 307, 308]

interface SettingsViewProps {
  onUnauthorized: () => void
}

function toForm(settings: AppSettings): SettingsForm {
  return {
    ipSource: settings.ip_source,
    codeMinLength: String(settings.code_min_length),
    codeMaxLength: String(settings.code_max_length),
    codeDigits: settings.code_digits,
    codeUppercase: settings.code_uppercase,
    codeLowercase: settings.code_lowercase,
    codeFilter: settings.code_filter,
    recordOrphans: settings.record_orphans,
    defaultRedirectStatus: settings.default_redirect_status,
    redisMaxMemory: String(settings.redis_max_memory_mb),
  }
}

export function SettingsView({ onUnauthorized }: SettingsViewProps) {
  const formId = useId()
  const ipId = useId()
  const minId = useId()
  const maxId = useId()
  const filterId = useId()
  const statusId = useId()
  const redisId = useId()
  const geoId = useId()

  const [form, setForm] = useState<SettingsForm | null>(null)
  const [sources, setSources] = useState<IPSource[]>([])
  const [geo, setGeo] = useState<GeoStatus | null>(null)
  const [geoFile, setGeoFile] = useState<File | null>(null)
  const [geoInputKey, setGeoInputKey] = useState(0)
  const [uploadingGeo, setUploadingGeo] = useState(false)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const { notify } = useToast()

  useEffect(() => {
    let cancelled = false
    setLoading(true)
    setError('')
    Promise.all([
      api.settings(),
      api.ipSources().catch(() => [] as IPSource[]),
      api.geoStatus(),
    ])
      .then(([settings, nextSources, nextGeo]) => {
        if (cancelled) {
          return
        }
        setForm(toForm(settings))
        setSources(nextSources)
        setGeo(nextGeo)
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
  }, [onUnauthorized])

  const edit = (patch: Partial<SettingsForm>) => {
    setForm((current) => (current ? { ...current, ...patch } : current))
  }

  const uploadGeoDatabase = async () => {
    if (!geoFile) {
      notify('请选择 mmdb 文件.', 'error')
      return
    }
    setUploadingGeo(true)
    try {
      const status = await api.uploadGeo(geoFile)
      setGeo(status)
      setGeoFile(null)
      setGeoInputKey((value) => value + 1)
      notify('GeoIP 数据库已上传, 历史访问将异步解析.', 'success')
    } catch (err) {
      if (err instanceof UnauthorizedError) {
        notify('登录状态已失效.', 'error')
        onUnauthorized()
        return
      }
      notify(errorMessage(err), 'error')
    } finally {
      setUploadingGeo(false)
    }
  }

  const sourceOptions = [
    ...new Set([form?.ipSource ?? '', ...commonSources, ...sources.map((item) => item.source)]),
  ].filter(Boolean)

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    if (!form) {
      return
    }
    const min = Number(form.codeMinLength)
    const max = Number(form.codeMaxLength)
    if (!Number.isInteger(min) || !Number.isInteger(max) || min < 1 || max > 64 || min > max) {
      notify('随机路径长度需在 1-64 之间且最小值不大于最大值.', 'error')
      return
    }
    if (!form.codeDigits && !form.codeUppercase && !form.codeLowercase) {
      notify('至少需要启用一种字符类型.', 'error')
      return
    }
    const memory = Number(form.redisMaxMemory)
    if (!Number.isInteger(memory) || memory < 0 || memory > 1_048_576) {
      notify('Redis 内存上限超出范围.', 'error')
      return
    }

    setSubmitting(true)
    setError('')
    try {
      const payload: AppSettings = {
        ip_source: form.ipSource,
        code_min_length: min,
        code_max_length: max,
        code_digits: form.codeDigits,
        code_uppercase: form.codeUppercase,
        code_lowercase: form.codeLowercase,
        code_filter: form.codeFilter,
        record_orphans: form.recordOrphans,
        default_redirect_status: form.defaultRedirectStatus,
        redis_max_memory_mb: memory,
      }
      const settings = await api.updateSettings(payload)
      setForm(toForm(settings))
      notify('设置已保存.', 'success')
    } catch (err) {
      if (err instanceof UnauthorizedError) {
        notify('登录状态已失效.', 'error')
        onUnauthorized()
        return
      }
      notify(errorMessage(err), 'error')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div>
      <PageHeader title="设置" />

      {error ? (
        <div className="mb-4">
          <ErrorAlert>{error}</ErrorAlert>
        </div>
      ) : null}

      {loading || !form ? (
        <div className="flex justify-center py-16">
          <Spinner className="h-5 w-5 text-brand" />
        </div>
      ) : (
        <form id={formId} onSubmit={submit} className="space-y-4">
          <Card className="p-4 sm:p-5">
            <h2 className="mb-4 text-sm font-semibold text-ink">路径生成规则</h2>
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <div>
                <Label htmlFor={minId}>最短长度</Label>
                <Input
                  id={minId}
                  type="number"
                  min={1}
                  max={64}
                  value={form.codeMinLength}
                  onChange={(event) => edit({ codeMinLength: event.target.value })}
                />
              </div>
              <div>
                <Label htmlFor={maxId}>最长长度</Label>
                <Input
                  id={maxId}
                  type="number"
                  min={1}
                  max={64}
                  value={form.codeMaxLength}
                  onChange={(event) => edit({ codeMaxLength: event.target.value })}
                />
              </div>
            </div>
            <div className="mt-4 flex flex-wrap gap-x-6 gap-y-2">
              <CheckboxField
                label="数字"
                checked={form.codeDigits}
                onChange={(codeDigits) => edit({ codeDigits })}
              />
              <CheckboxField
                label="大写字母"
                checked={form.codeUppercase}
                onChange={(codeUppercase) => edit({ codeUppercase })}
              />
              <CheckboxField
                label="小写字母"
                checked={form.codeLowercase}
                onChange={(codeLowercase) => edit({ codeLowercase })}
              />
            </div>
            <div className="mt-4">
              <Label htmlFor={filterId}>过滤字符（英文逗号分隔）</Label>
              <Input
                id={filterId}
                value={form.codeFilter}
                onChange={(event) => edit({ codeFilter: event.target.value })}
                placeholder="i,l,L"
                autoComplete="off"
              />
            </div>
          </Card>

          <Card className="p-4 sm:p-5">
            <h2 className="mb-4 text-sm font-semibold text-ink">访客 IP 来源</h2>
            <div>
              <Label htmlFor={ipId}>来源</Label>
              <Select
                id={ipId}
                value={form.ipSource}
                onChange={(event) => edit({ ipSource: event.target.value })}
              >
                {sourceOptions.map((source) => {
                  const sample = sources.find((item) => item.source === source)
                  return (
                    <option key={source} value={source}>
                      {sample ? `${source} (${sample.ip})` : source}
                    </option>
                  )
                })}
              </Select>
            </div>
          </Card>

          <Card className="p-4 sm:p-5">
            <h2 className="mb-4 text-sm font-semibold text-ink">GeoIP 数据库</h2>
            <div className="max-w-lg space-y-3">
              <div>
                <Label htmlFor={geoId}>mmdb 文件</Label>
                <Input
                  key={geoInputKey}
                  id={geoId}
                  type="file"
                  accept=".mmdb,application/octet-stream"
                  onChange={(event) => setGeoFile(event.target.files?.[0] ?? null)}
                />
              </div>
              <div className="flex items-center gap-3">
                <Button type="button" variant="secondary" size="sm" onClick={uploadGeoDatabase} disabled={uploadingGeo || !geoFile}>
                  {uploadingGeo ? <Spinner className="h-3.5 w-3.5 text-muted" /> : null}
                  上传
                </Button>
                {geo?.configured ? (
                  <span className="truncate text-xs text-muted" title={geo.filename}>
                    {geo.filename}
                    {geo.uploaded_at ? ` · ${formatDateTime(geo.uploaded_at)}` : ''}
                  </span>
                ) : (
                  <span className="text-xs text-muted">尚未上传</span>
                )}
              </div>
            </div>
          </Card>

          <Card className="p-4 sm:p-5">
            <h2 className="mb-4 text-sm font-semibold text-ink">重定向与记录</h2>
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <div>
                <Label htmlFor={statusId}>默认重定向状态</Label>
                <Select
                  id={statusId}
                  value={String(form.defaultRedirectStatus)}
                  onChange={(event) => edit({ defaultRedirectStatus: Number(event.target.value) })}
                >
                  {redirectStatuses.map((status) => (
                    <option key={status} value={String(status)}>
                      {status}
                    </option>
                  ))}
                </Select>
              </div>
            </div>
            <div className="mt-4">
              <CheckboxField
                label="记录孤立请求"
                checked={form.recordOrphans}
                onChange={(recordOrphans) => edit({ recordOrphans })}
              />
            </div>
          </Card>

          <Card className="p-4 sm:p-5">
            <h2 className="mb-4 text-sm font-semibold text-ink">Redis</h2>
            <div className="max-w-xs">
              <Label htmlFor={redisId}>内存上限（MB，0 表示不限制）</Label>
              <Input
                id={redisId}
                type="number"
                min={0}
                max={1_048_576}
                value={form.redisMaxMemory}
                onChange={(event) => edit({ redisMaxMemory: event.target.value })}
              />
            </div>
          </Card>

          <div className="flex items-center justify-end gap-3">
            <Button type="submit" disabled={submitting}>
              {submitting ? <Spinner className="h-4 w-4 text-white" /> : null}
              保存设置
            </Button>
          </div>
        </form>
      )}
    </div>
  )
}
