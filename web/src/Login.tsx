import { useId, useState } from 'react'
import type { FormEvent } from 'react'
import { api, errorMessage } from './api'
import { Button, Card, Input, Label, Spinner } from './components/ui'
import { useToast } from './components/toast'
import { IcLogo } from './components/icons'

interface LoginProps {
  onAuthenticated: (username: string) => void
}

export function Login({ onAuthenticated }: LoginProps) {
  const usernameId = useId()
  const passwordId = useId()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const { notify } = useToast()

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    if (!username.trim() || !password) {
      notify('请输入用户名和密码.', 'error')
      return
    }
    setSubmitting(true)
    try {
      const account = await api.login(username.trim(), password)
      onAuthenticated(account.username)
    } catch (err) {
      notify(errorMessage(err), 'error')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="flex min-h-[calc(100vh-3.5rem)] items-center justify-center px-4 py-10">
      <div className="w-full max-w-[400px]">
        <div className="mb-5 flex flex-col items-center gap-2">
          <span className="flex h-12 w-12 items-center justify-center rounded-xl bg-brand text-white shadow-sm">
            <IcLogo className="h-6 w-6" />
          </span>
          <h1 className="text-xl font-semibold text-ink">登录 Golinks</h1>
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
                autoComplete="current-password"
              />
            </div>
            <Button type="submit" className="w-full" disabled={submitting}>
              {submitting ? <Spinner className="h-4 w-4 text-white" /> : null}
              {submitting ? '登录中' : '登录'}
            </Button>
          </form>
        </Card>
      </div>
    </div>
  )
}
