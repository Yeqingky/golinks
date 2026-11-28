import { useId, useState } from 'react'
import type { FormEvent } from 'react'
import { api, errorMessage } from './api'
import { Button, Card, Input, Label, Spinner } from './components/ui'
import { useToast } from './components/toast'
import { IcLogo } from './components/icons'

interface SetupProps {
  onAuthenticated: (username: string) => void
}

export function Setup({ onAuthenticated }: SetupProps) {
  const usernameId = useId()
  const passwordId = useId()
  const confirmId = useId()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [confirm, setConfirm] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const { notify } = useToast()

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    if (!username.trim()) {
      notify('请输入用户名.', 'error')
      return
    }
    if (password.length < 8) {
      notify('密码长度需为 8-72 个字符.', 'error')
      return
    }
    if (password !== confirm) {
      notify('两次输入的密码不一致.', 'error')
      return
    }
    setSubmitting(true)
    try {
      const account = await api.setup(username.trim(), password)
      notify('管理员账号已创建.', 'success')
      onAuthenticated(account.username)
    } catch (err) {
      notify(errorMessage(err), 'error')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="flex min-h-[calc(100vh-3.5rem)] items-center justify-center px-4 py-10">
      <div className="w-full max-w-[420px]">
        <div className="mb-5 flex flex-col items-center gap-2">
          <span className="flex h-12 w-12 items-center justify-center rounded-xl bg-brand text-white shadow-sm">
            <IcLogo className="h-6 w-6" />
          </span>
          <h1 className="text-xl font-semibold text-ink">创建管理员账号</h1>
          <p className="text-sm text-muted">首次使用, 请创建管理员账号.</p>
        </div>

        <Card className="p-6 shadow-sm">
          <form onSubmit={submit} className="space-y-4">
            <div>
              <Label htmlFor={usernameId}>用户名</Label>
              <Input
                id={usernameId}
                value={username}
                onChange={(event) => setUsername(event.target.value)}
                autoComplete="username"
                minLength={3}
                maxLength={32}
                autoFocus
              />
            </div>
            <div>
              <Label htmlFor={passwordId}>密码</Label>
              <Input
                id={passwordId}
                type="password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                autoComplete="new-password"
                minLength={8}
              />
            </div>
            <div>
              <Label htmlFor={confirmId}>确认密码</Label>
              <Input
                id={confirmId}
                type="password"
                value={confirm}
                onChange={(event) => setConfirm(event.target.value)}
                autoComplete="new-password"
              />
            </div>
            <Button type="submit" className="w-full" disabled={submitting}>
              {submitting ? <Spinner className="h-4 w-4 text-white" /> : null}
              {submitting ? '创建中' : '创建账号'}
            </Button>
          </form>
        </Card>
      </div>
    </div>
  )
}
