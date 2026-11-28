import { useState } from 'react'
import { api, errorMessage, UnauthorizedError } from './api'
import type { Link } from './types'
import { Button, Modal, Spinner } from './components/ui'
import { useToast } from './components/toast'

interface DeleteLinkDialogProps {
  link: Link
  onClose: () => void
  onDeleted: () => void
  onUnauthorized: () => void
}

export function DeleteLinkDialog({ link, onClose, onDeleted, onUnauthorized }: DeleteLinkDialogProps) {
  const [deleting, setDeleting] = useState(false)
  const { notify } = useToast()

  const remove = async () => {
    setDeleting(true)
    try {
      await api.deleteLink(link.id)
      notify(`已删除 /${link.code}.`, 'success')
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
      title="删除短链"
      onClose={onClose}
      footer={
        <>
          <Button variant="secondary" onClick={onClose} disabled={deleting}>
            取消
          </Button>
          <Button variant="danger" onClick={remove} disabled={deleting}>
            {deleting ? <Spinner className="h-4 w-4 text-white" /> : null}
            删除
          </Button>
        </>
      }
    >
      <div className="space-y-3">
        <p className="text-sm text-ink">
          确定删除 <span className="font-mono font-medium text-brand">/{link.code}</span>？
        </p>
        <p className="text-sm text-muted">相关点击记录也会一并删除.</p>
      </div>
    </Modal>
  )
}
