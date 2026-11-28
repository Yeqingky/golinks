import { useState } from 'react'
import { api, errorMessage, UnauthorizedError } from './api'
import type { Domain } from './types'
import { Button, Modal, Spinner } from './components/ui'
import { useToast } from './components/toast'

interface DeleteDomainDialogProps {
  domain: Domain
  onClose: () => void
  onDeleted: () => void
  onUnauthorized: () => void
}

export function DeleteDomainDialog({ domain, onClose, onDeleted, onUnauthorized }: DeleteDomainDialogProps) {
  const [deleting, setDeleting] = useState(false)
  const { notify } = useToast()
  const blocked = domain.link_count > 0

  const remove = async () => {
    setDeleting(true)
    try {
      await api.deleteDomain(domain.id)
      notify(`域名 ${domain.host} 已删除.`, 'success')
      onDeleted()
    } catch (err) {
      if (err instanceof UnauthorizedError) {
        notify('登录状态已失效.', 'error')
        onUnauthorized()
        return
      }
      notify(errorMessage(err), 'error')
    } finally {
      setDeleting(false)
    }
  }

  return (
    <Modal
      open
      title="删除域名"
      onClose={onClose}
      footer={
        <>
          <Button variant="secondary" onClick={onClose} disabled={deleting}>
            取消
          </Button>
          <Button variant="danger" onClick={remove} disabled={deleting || blocked}>
            {deleting ? <Spinner className="h-4 w-4 text-white" /> : null}
            删除
          </Button>
        </>
      }
    >
      <div className="space-y-3">
        <p className="text-sm text-ink">
          确定删除 <span className="font-medium">{domain.host}</span>？
        </p>
        {blocked ? (
          <p className="text-sm text-muted">该域名下仍有 {domain.link_count} 条短链, 需先删除短链.</p>
        ) : (
          <p className="text-sm text-muted">该域名的重定向规则也会一并删除.</p>
        )}
      </div>
    </Modal>
  )
}
