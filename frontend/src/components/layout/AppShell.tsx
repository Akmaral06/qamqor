import type { ReactNode } from 'react'
import { Link, NavLink } from 'react-router-dom'
import clsx from 'clsx'
import { useAuth } from '../../hooks/useAuth'

interface NavItem {
  to: string
  label: string
  badge?: number
}

export function AppShell({ navItems, children }: { navItems: NavItem[]; children: ReactNode }) {
  const { user, logout } = useAuth()
  const initial = user?.full_name?.trim()?.[0]?.toUpperCase() ?? '?'

  return (
      <div className="flex min-h-screen">
        <aside className="flex w-64 shrink-0 flex-col border-r border-slate-800 bg-ink-900">
          {/* "/about" (not "/") always shows the marketing page, even while
            logged in - "/" would immediately bounce back to this dashboard. */}
          <Link
              to="/about"
              className="flex items-center gap-2 border-b border-slate-800 px-5 py-4 transition-colors hover:bg-white/5"
              title="На главную страницу Qamqor"
          >
            <span className="h-5 w-1 bg-accent-600" />
            <span className="text-lg font-bold uppercase tracking-wide text-white">Qamqor</span>
          </Link>
          <nav className="flex-1 space-y-1 px-3 py-4">
            {navItems.map((item) => (
                <NavLink
                    key={item.to}
                    to={item.to}
                    end={item.to.split('/').length <= 2}
                    className={({ isActive }) =>
                        clsx(
                            'flex items-center justify-between gap-2 border-l-2 px-3 py-2 text-sm font-medium uppercase tracking-wide transition-colors',
                            isActive
                                ? 'border-accent-600 bg-white/5 text-white'
                                : 'border-transparent text-slate-400 hover:bg-white/5 hover:text-slate-100',
                        )
                    }
                >
                  <span>{item.label}</span>
                  {Boolean(item.badge) && (
                      <span className="flex h-5 min-w-5 items-center justify-center rounded-full bg-accent-600 px-1.5 text-[11px] font-semibold normal-case tracking-normal text-white">
                  {item.badge}
                </span>
                  )}
                </NavLink>
            ))}
          </nav>
          <div className="flex items-center gap-3 border-t border-slate-800 px-4 py-4">
          <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-accent-600 text-sm font-semibold text-white">
            {initial}
          </span>
            <div className="min-w-0 flex-1">
              <p className="truncate text-sm font-medium text-slate-100">{user?.full_name}</p>
              <p className="truncate text-xs text-slate-500">{user?.email}</p>
            </div>
          </div>
          <div className="border-t border-slate-800 px-4 py-3">
            <button
                onClick={logout}
                className="text-xs font-semibold uppercase tracking-wide text-red-400 transition-colors hover:text-red-300 hover:underline"
            >
              Выйти
            </button>
          </div>
        </aside>
        <main className="flex-1 overflow-y-auto bg-ink-900 px-8 py-8">
          <div className="mx-auto max-w-6xl">{children}</div>
        </main>
      </div>
  )
}