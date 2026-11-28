import { useState } from 'react'
import { LinksView } from './LinksView'
import { DomainsView } from './DomainsView'
import { SettingsView } from './SettingsView'
import { StatsView } from './StatsView'
import { cx } from './components/ui'
import { IcChart, IcGear, IcGlobe, IcLink } from './components/icons'

type View = 'stats' | 'links' | 'domains' | 'settings'

const navItems: Array<{ view: View; label: string; Icon: typeof IcLink }> = [
  { view: 'stats', label: '统计', Icon: IcChart },
  { view: 'links', label: '短链管理', Icon: IcLink },
  { view: 'domains', label: '域名管理', Icon: IcGlobe },
  { view: 'settings', label: '设置', Icon: IcGear },
]

interface WorkspaceProps {
  onUnauthorized: () => void
}

export function Workspace({ onUnauthorized }: WorkspaceProps) {
  const [view, setView] = useState<View>('links')

  return (
    <div className="mx-auto flex w-full max-w-6xl gap-6 px-4 py-6">
      <aside className="hidden w-44 shrink-0 md:block">
        <nav aria-label="主导航" className="sticky top-[4.5rem] space-y-1">
          {navItems.map(({ view: itemView, label, Icon }) => (
            <button
              key={itemView}
              type="button"
              aria-current={view === itemView ? 'page' : undefined}
              onClick={() => setView(itemView)}
              className={cx(
                'flex w-full items-center gap-2 rounded-md px-3 py-2 text-sm font-medium transition-colors',
                view === itemView
                  ? 'bg-accent-soft text-brand'
                  : 'text-muted hover:bg-surface hover:text-ink',
              )}
            >
              <Icon className="h-4 w-4" />
              {label}
            </button>
          ))}
        </nav>
      </aside>

      <div className="min-w-0 flex-1">
        <nav
          aria-label="主导航"
          className="-mx-4 mb-4 flex gap-1 overflow-x-auto border-b border-line bg-surface px-4 py-2 md:hidden"
        >
          {navItems.map(({ view: itemView, label, Icon }) => (
            <button
              key={itemView}
              type="button"
              aria-current={view === itemView ? 'page' : undefined}
              onClick={() => setView(itemView)}
              className={cx(
                'flex shrink-0 items-center gap-1.5 rounded-md px-3 py-1.5 text-sm font-medium transition-colors',
                view === itemView
                  ? 'bg-accent-soft text-brand'
                  : 'text-muted hover:bg-surface-alt hover:text-ink',
              )}
            >
              <Icon className="h-4 w-4" />
              {label}
            </button>
          ))}
        </nav>

        {view === 'stats' ? (
          <StatsView
            onUnauthorized={onUnauthorized}
            onGoSettings={() => setView('settings')}
          />
        ) : null}
        {view === 'links' ? (
          <LinksView
            onUnauthorized={onUnauthorized}
            onManageDomains={() => setView('domains')}
          />
        ) : null}
        {view === 'domains' ? <DomainsView onUnauthorized={onUnauthorized} /> : null}
        {view === 'settings' ? <SettingsView onUnauthorized={onUnauthorized} /> : null}
      </div>
    </div>
  )
}
