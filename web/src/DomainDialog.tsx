import { useId, useState } from 'react'
import type { FormEvent } from 'react'
import { api, errorMessage, UnauthorizedError } from './api'
import type { Domain, DomainInput } from './types'
import { Button, Input, Label, Modal, Spinner } from './components/ui'
import { useToast } from './components/toast'

interface DomainDialogProps {
  domain?: Domain
  onClose: () => void
  onSaved: (domain: Domain) => void
  onUnauthorized: () => void
}

function validTargetURL(value: string): boolean {
  if (!value.trim()) {
    return true
  }
  try {
    const url = new URL(value.trim())
    return url.protocol === 'http:' || url.protocol === 'https:'
  } catch {
    return false
  }
}

export function DomainDialog({ domain, onClose, onSaved, onUnauthorized }: DomainDialogProps) {
  const formId = useId()
  const hostId = useId()
  const baseId = useId()
  const notFoundId = useId()
  const invalidId = useId()

  const [host, setHost] = useState(domain?.host ?? '')
  const [baseURL, setBaseURL] = useState(domain?.base_url ?? '')
  const [notFoundURL, setNotFoundURL] = useState(domain?.not_found_url ?? '')
  const [invalidURL, setInvalidURL] = useState(domain?.invalid_url ?? '')
  const [submitting, setSubmitting] = useState(false)
  const { notify } = useToast()
  const fail = (message: string) => notify(message, 'error')

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    const cleanHost = host.trim()
    if (!cleanHost) {
      fail('请输入域名')
      return
    }
    if (/[/:?#\s]/.test(cleanHost)) {
      fail('域名格式不正确')
      return
    }
    for (const [label, value] of [
      ['基础重定向', baseURL],
      ['常规 404 重定向', notFoundURL],
      ['无效短链重定向', invalidURL],
    ] as const) {
      if (!validTargetURL(value)) {
        fail(`${label}必须是 http 或 https URL`)
        return
      }
    }

    const payload: DomainInput = {
      host: cleanHost,
      base_url: baseURL.trim(),
      not_found_url: notFoundURL.trim(),
      invalid_url: invalidURL.trim(),
    }
    setSubmitting(true)
    try {
      const result = domain
        ? await api.updateDomain(domain.id, payload)
        : await api.createDomain(payload)
      notify(domain ? '域名已保存.' : '域名已添加.', 'success')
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
      title={domain ? '编辑域名' : '添加域名'}
      onClose={onClose}
      maxWidth="max-w-lg"
      footer={
        <>
          <Button variant="secondary" onClick={onClose} disabled={submitting}>
            取消
          </Button>
          <Button type="submit" form={formId} disabled={submitting}>
            {submitting ? <Spinner className="h-4 w-4 text-white" /> : null}
            {domain ? '保存' : '添加'}
          </Button>
        </>
      }
    >
      <form id={formId} onSubmit={submit} className="space-y-4">
        <div>
          <Label htmlFor={hostId}>域名</Label>
          <Input
            id={hostId}
            value={host}
            onChange={(event) => setHost(event.target.value)}
            placeholder="example.com"
            autoComplete="off"
            autoFocus
          />
        </div>
        <div>
          <Label htmlFor={baseId}>基础重定向（可选）</Label>
          <Input
            id={baseId}
            value={baseURL}
            onChange={(event) => setBaseURL(event.target.value)}
            placeholder="https://example.com/"
            autoComplete="off"
          />
        </div>
        <div>
          <Label htmlFor={notFoundId}>常规 404 重定向（可选）</Label>
          <Input
            id={notFoundId}
            value={notFoundURL}
            onChange={(event) => setNotFoundURL(event.target.value)}
            placeholder="https://example.com/404"
            autoComplete="off"
          />
        </div>
        <div>
          <Label htmlFor={invalidId}>无效短链重定向（可选）</Label>
          <Input
            id={invalidId}
            value={invalidURL}
            onChange={(event) => setInvalidURL(event.target.value)}
            placeholder="https://example.com/"
            autoComplete="off"
          />
        </div>
      </form>
    </Modal>
  )
}
