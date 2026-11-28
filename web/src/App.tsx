import { useCallback, useEffect, useState } from 'react'
import { api, errorMessage, UnauthorizedError } from './api'
import { AppHeader } from './AppHeader'
import { Workspace } from './Workspace'
import { Login } from './Login'
import { Setup } from './Setup'
import { SettingsDialog } from './SettingsDialog'
import { Button, Card, Spinner } from './components/ui'
import { IcAlert } from './components/icons'

type AppState =
  | { status: 'loading' }
  | { status: 'setup' }
  | { status: 'anon' }
  | { status: 'authed'; username: string }
  | { status: 'error'; message: string }

export default function App() {
  const [state, setState] = useState<AppState>({ status: 'loading' })
  const [settingsOpen, setSettingsOpen] = useState(false)

  const bootstrap = useCallback(async () => {
    setState({ status: 'loading' })
    try {
      const account = await api.me()
      setState({ status: 'authed', username: account.username })
    } catch (err) {
      if (!(err instanceof UnauthorizedError)) {
        setState({ status: 'error', message: errorMessage(err) })
        return
      }
      try {
        const setup = await api.setupStatus()
        setState({ status: setup.required ? 'setup' : 'anon' })
      } catch (inner) {
        setState({ status: 'error', message: errorMessage(inner) })
      }
    }
  }, [])

  useEffect(() => {
    void bootstrap()
  }, [bootstrap])

  const goAnonymous = useCallback(() => setState({ status: 'anon' }), [])

  const logout = async () => {
    try {
      await api.logout()
    } catch {
      // The local session is cleared even when the request fails.
    }
    setSettingsOpen(false)
    goAnonymous()
  }

  const username = state.status === 'authed' ? state.username : undefined

  return (
    <div className="min-h-full bg-page">
      <AppHeader
        username={username}
        onSettings={() => setSettingsOpen(true)}
        onLogout={() => void logout()}
      />

      {state.status === 'loading' ? (
        <div className="flex min-h-[calc(100vh-3.5rem)] items-center justify-center">
          <Spinner className="h-6 w-6 text-brand" />
        </div>
      ) : null}

      {state.status === 'error' ? (
        <div className="flex min-h-[calc(100vh-3.5rem)] items-center justify-center px-4">
          <Card className="w-full max-w-sm p-6 text-center">
            <IcAlert className="mx-auto h-6 w-6 text-danger" />
            <h1 className="mt-2 text-base font-semibold text-ink">无法加载应用</h1>
            <p className="mt-1 text-sm text-muted">{state.message}</p>
            <Button className="mt-4" onClick={() => void bootstrap()}>
              重试
            </Button>
          </Card>
        </div>
      ) : null}

      {state.status === 'setup' ? (
        <Setup
          onAuthenticated={(nextUsername) => setState({ status: 'authed', username: nextUsername })}
        />
      ) : null}

      {state.status === 'anon' ? (
        <Login
          onAuthenticated={(nextUsername) => setState({ status: 'authed', username: nextUsername })}
        />
      ) : null}

      {state.status === 'authed' ? <Workspace onUnauthorized={goAnonymous} /> : null}

      {state.status === 'authed' && settingsOpen ? (
        <SettingsDialog
          username={state.username}
          onClose={() => setSettingsOpen(false)}
          onSaved={(nextUsername) => {
            setSettingsOpen(false)
            setState({ status: 'authed', username: nextUsername })
          }}
          onUnauthorized={() => {
            setSettingsOpen(false)
            goAnonymous()
          }}
        />
      ) : null}
    </div>
  )
}
