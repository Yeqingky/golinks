import { useId, useState } from 'react'
import type { FormEvent } from 'react'
import { api, errorMessage, UnauthorizedError } from './api'
import { Button, Input, Label, Modal, Spinner } from './components/ui'
import { useToast } from './components/toast'

interface SettingsDialogProps {
  username: string
  onClose: () => void
  onSaved: (username: string) => void
  onUnauthorized: () => void
}

export function SettingsDialog({ username, onClose, onSaved, onUnauthorized }: SettingsDialogProps) {
  const usernameId = useId()
  const passwordId = useId()
  const [nextUsername, setNextUsername] = useState(username)
  const [nextPassword, setNextPassword] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const { notify } = useToast()

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    if (!nextUsername.trim()) {
      notify('请输入用户名.', 'error')
      return
    }
    if (nextPassword && nextPassword.length < 8) {
      notify('密码长度需为 8-72 个字符.', 'error')
      return
    }
    setSubmitting(true)
    try {
      const account = await api.updateAccount(nextUsername.trim(), nextPassword || undefined)
      notify('账号设置已保存.', 'success')
      onSaved(account.username)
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
    <Modal
      open
      title="账号设置"
      onClose={onClose}
      footer={
        <>
          <Button variant="secondary" onClick={onClose} disabled={submitting}>
            取消
          </Button>
          <Button type="submit" form="account-settings-form" disabled={submitting}>
            {submitting ? <Spinner className="h-4 w-4 text-white" /> : null}
            保存
          </Button>
        </>
      }
    >
      <form id="account-settings-form" onSubmit={submit} className="space-y-4">
        <div>
          <Label htmlFor={usernameId}>用户名</Label>
          <Input
            id={usernameId}
            value={nextUsername}
            onChange={(event) => setNextUsername(event.target.value)}
            minLength={3}
            maxLength={32}
            autoComplete="username"
            autoFocus
          />
        </div>
        <div>
          <Label htmlFor={passwordId}>新密码（可选）</Label>
          <Input
            id={passwordId}
            type="password"
            value={nextPassword}
            onChange={(event) => setNextPassword(event.target.value)}
            placeholder="留空则不修改"
            autoComplete="new-password"
            minLength={8}
          />
        </div>
      </form>
    </Modal>
  )
}
