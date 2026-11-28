import { useId, useState } from 'react'
import type { FormEvent } from 'react'
import { api, errorMessage, UnauthorizedError } from './api'
import type { Domain, Link } from './types'
import { Button, CheckboxField, Input, Label, Modal, Select, Spinner } from './components/ui'
import { useToast } from './components/toast'
import { fromDatetimeLocal, toDatetimeLocal } from './lib/format'

interface LinkDialogProps {
  mode: 'create' | 'edit'
  link?: Link
  domains: Domain[]
  onClose: () => void
  onSaved: (link: Link) => void
  onUnauthorized: () => void
}

const codePattern = /^[A-Za-z0-9_-]{1,64}$/
const redirectStatuses = [301, 302, 307, 308]

function splitTags(value: string): string[] {
  const tags: string[] = []
  const seen = new Set<string>()
  for (const raw of value.split(/[,，]/)) {
    const tag = raw.trim()
    if (!tag || seen.has(tag)) {
      continue
    }
    seen.add(tag)
    tags.push(tag)
  }
  return tags
}

export function LinkDialog({ mode, link, domains, onClose, onSaved, onUnauthorized }: LinkDialogProps) {
  const formId = useId()
  const domainId = useId()
  const urlId = useId()
  const codeId = useId()
  const titleId = useId()
  const tagsId = useId()
  const startsId = useId()
  const expiresId = useId()
  const maxClicksId = useId()
  const statusId = useId()

  const [selectedDomain, setSelectedDomain] = useState<number>(link?.domain_id ?? domains[0]?.id ?? 0)
  const [url, setUrl] = useState(link?.url ?? '')
  const [code, setCode] = useState('')
  const [title, setTitle] = useState(link?.title ?? '')
  const [tags, setTags] = useState((link?.tags ?? []).join(', '))
  const [starts, setStarts] = useState(toDatetimeLocal(link?.starts_at ?? null))
  const [expires, setExpires] = useState(toDatetimeLocal(link?.expires_at ?? null))
  const [maxClicks, setMaxClicks] = useState(link?.max_clicks?.toString() ?? '')
  const [redirectStatus, setRedirectStatus] = useState(
    link?.redirect_status ? String(link.redirect_status) : 'default',
  )
  const [forwardQuery, setForwardQuery] = useState(link?.forward_query ?? false)
  const [allowIndexing, setAllowIndexing] = useState(link?.allow_indexing ?? false)
  const [submitting, setSubmitting] = useState(false)
  const { notify } = useToast()
  const fail = (message: string) => notify(message, 'error')

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    if (mode === 'create' && selectedDomain < 1) {
      fail('请选择域名')
      return
    }
    const target = url.trim()
    if (!target) {
      fail('请输入目标 URL')
      return
    }
    try {
      const parsed = new URL(target)
      if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') {
        fail('目标 URL 仅支持 http 或 https')
        return
      }
    } catch {
      fail('目标 URL 格式不正确')
      return
    }

    const shortCode = code.trim()
    if (mode === 'create' && shortCode && !codePattern.test(shortCode)) {
      fail('短码需为 1-64 位字母、数字、- 或 _')
      return
    }
    const cleanTitle = title.trim()
    if (!cleanTitle) {
      fail('标题不能为空')
      return
    }
    if ([...cleanTitle].length > 256) {
      fail('标题不能超过 256 个字符')
      return
    }
    const tagList = splitTags(tags)
    if (tagList.length > 10) {
      fail('标签不能超过 10 个')
      return
    }
    if (tagList.some((tag) => [...tag].length > 32)) {
      fail('单个标签不能超过 32 个字符')
      return
    }

    let startsAt: string | null = null
    if (starts) {
      const parsed = new Date(starts)
      if (Number.isNaN(parsed.getTime())) {
        fail('起始时间格式不正确')
        return
      }
      startsAt = fromDatetimeLocal(starts)
    }
    let expiresAt: string | null = null
    if (expires) {
      const parsed = new Date(expires)
      if (Number.isNaN(parsed.getTime())) {
        fail('过期时间格式不正确')
        return
      }
      if (parsed.getTime() <= Date.now()) {
        fail('过期时间必须晚于当前时间')
        return
      }
      expiresAt = fromDatetimeLocal(expires)
    }
    if (startsAt && expiresAt && new Date(startsAt) >= new Date(expiresAt)) {
      fail('起始时间必须早于过期时间')
      return
    }

    let maxClicksValue: number | null = null
    if (maxClicks.trim()) {
      const parsed = Number(maxClicks)
      if (!Number.isInteger(parsed) || parsed < 1) {
        fail('访问次数上限必须为大于 0 的整数')
        return
      }
      maxClicksValue = parsed
    }

    const statusValue = redirectStatus === 'default' ? null : Number(redirectStatus)
    if (statusValue !== null && !redirectStatuses.includes(statusValue)) {
      fail('重定向状态不正确')
      return
    }

    setSubmitting(true)
    try {
      const payload = {
        url: target,
        title: cleanTitle,
        tags: tagList,
        starts_at: startsAt,
        expires_at: expiresAt,
        max_clicks: maxClicksValue,
        redirect_status: statusValue,
        forward_query: forwardQuery,
        allow_indexing: allowIndexing,
      }
      const result =
        mode === 'create'
          ? await api.createLink({
              ...payload,
              domain_id: selectedDomain,
              code: shortCode || undefined,
            })
          : await api.updateLink(link!.id, payload)
      notify(mode === 'create' ? `已创建 /${result.code}.` : `已保存 /${result.code}.`, 'success')
      onSaved(result)
    } catch (err) {
      if (err instanceof UnauthorizedError) {
        notify('登录状态已失效.', 'error')
        onUnauthorized()
        return
      }
      fail(errorMessage(err))
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Modal
      open
      title={mode === 'create' ? '新建短链' : `编辑 /${link?.code ?? ''}`}
      onClose={onClose}
      maxWidth="max-w-2xl"
      footer={
        <>
          <Button variant="secondary" onClick={onClose} disabled={submitting}>
            取消
          </Button>
          <Button type="submit" form={formId} disabled={submitting}>
            {submitting ? <Spinner className="h-4 w-4 text-white" /> : null}
            {mode === 'create' ? '创建' : '保存'}
          </Button>
        </>
      }
    >
      <form id={formId} onSubmit={submit} className="space-y-4">
        {mode === 'edit' && link ? (
          <div className="flex flex-wrap items-center gap-x-2 gap-y-1 rounded-md border border-line bg-surface-alt px-3 py-2 text-sm">
            <span className="text-muted">域名</span>
            <span className="text-ink">{link.domain_host}</span>
            <span className="text-muted">路径</span>
            <span className="font-mono text-brand">/{link.code}</span>
          </div>
        ) : (
          <div>
            <Label htmlFor={domainId}>域名</Label>
            <Select
              id={domainId}
              value={String(selectedDomain)}
              onChange={(event) => setSelectedDomain(Number(event.target.value))}
              autoFocus
            >
              {domains.map((domain) => (
                <option key={domain.id} value={String(domain.id)}>
                  {domain.host}
                </option>
              ))}
            </Select>
          </div>
        )}

        <div>
          <Label htmlFor={urlId}>目标 URL</Label>
          <Input
            id={urlId}
            value={url}
            onChange={(event) => setUrl(event.target.value)}
            placeholder="https://example.com/path"
            autoComplete="off"
            autoFocus={mode === 'edit'}
          />
        </div>

        {mode === 'create' ? (
          <div>
            <Label htmlFor={codeId}>短码（可选）</Label>
            <Input
              id={codeId}
              value={code}
              onChange={(event) => setCode(event.target.value)}
              placeholder="留空按规则自动生成"
              autoComplete="off"
            />
          </div>
        ) : null}

        <div>
          <Label htmlFor={titleId}>标题</Label>
          <Input
            id={titleId}
            value={title}
            onChange={(event) => setTitle(event.target.value)}
            placeholder="短链备注"
            autoComplete="off"
          />
        </div>

        <div>
          <Label htmlFor={tagsId}>标签（可选）</Label>
          <Input
            id={tagsId}
            value={tags}
            onChange={(event) => setTags(event.target.value)}
            placeholder="使用英文逗号分隔"
            autoComplete="off"
          />
        </div>

        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div>
            <Label htmlFor={startsId}>起始时间（可选）</Label>
            <Input
              id={startsId}
              type="datetime-local"
              step={1}
              value={starts}
              onChange={(event) => setStarts(event.target.value)}
            />
          </div>
          <div>
            <Label htmlFor={expiresId}>过期时间（可选）</Label>
            <Input
              id={expiresId}
              type="datetime-local"
              step={1}
              value={expires}
              onChange={(event) => setExpires(event.target.value)}
            />
          </div>
          <div>
            <Label htmlFor={maxClicksId}>访问次数上限（可选）</Label>
            <Input
              id={maxClicksId}
              type="number"
              min={1}
              value={maxClicks}
              onChange={(event) => setMaxClicks(event.target.value)}
              placeholder="留空不限制"
            />
          </div>
          <div>
            <Label htmlFor={statusId}>重定向状态</Label>
            <Select
              id={statusId}
              value={redirectStatus}
              onChange={(event) => setRedirectStatus(event.target.value)}
            >
              <option value="default">使用全局默认</option>
              {redirectStatuses.map((status) => (
                <option key={status} value={String(status)}>
                  {status}
                </option>
              ))}
            </Select>
          </div>
        </div>

        <div className="flex flex-wrap gap-x-6 gap-y-2">
          <CheckboxField
            label="转发查询参数"
            checked={forwardQuery}
            onChange={setForwardQuery}
          />
          <CheckboxField
            label="允许搜索引擎收录"
            checked={allowIndexing}
            onChange={setAllowIndexing}
          />
        </div>
      </form>
    </Modal>
  )
}
