import { IcGear, IcLogo, IcLogout } from './components/icons'

interface AppHeaderProps {
  username?: string
  onSettings?: () => void
  onLogout?: () => void
}

export function AppHeader({ username, onSettings, onLogout }: AppHeaderProps) {
  return (
    <header className="sticky top-0 z-20 bg-nav text-white shadow-sm">
      <div className="mx-auto flex h-14 w-full max-w-6xl items-center justify-between gap-3 px-4">
        <a href="/admin" className="flex items-center gap-2 text-white no-underline">
          <span className="flex h-7 w-7 items-center justify-center rounded-md bg-white/10 ring-1 ring-white/15">
            <IcLogo className="h-4 w-4" />
          </span>
          <span className="text-sm font-semibold tracking-wide">Golinks</span>
        </a>

        {username ? (
          <div className="flex items-center gap-1">
            <span className="mr-1 hidden text-xs text-white/75 sm:inline">{username}</span>
            <button
              type="button"
              aria-label="账号设置"
              title="账号设置"
              onClick={onSettings}
              className="flex h-8 w-8 items-center justify-center rounded-md text-white transition-colors hover:bg-white/10 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-white/50"
            >
              <IcGear className="h-4 w-4" />
            </button>
            <button
              type="button"
              aria-label="退出登录"
              title="退出登录"
              onClick={onLogout}
              className="flex h-8 items-center gap-1.5 rounded-md px-2.5 text-xs font-medium text-white transition-colors hover:bg-white/10 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-white/50"
            >
              <IcLogout className="h-4 w-4" />
              <span className="hidden sm:inline">退出</span>
            </button>
          </div>
        ) : null}
      </div>
    </header>
  )
}
