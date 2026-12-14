import { useState, type ReactNode } from 'react'
import clsx from 'clsx'

export interface TabItem {
    key: string
    label: string
    content: ReactNode
    // Small count badge shown next to the tab label - e.g. unread messages
    // on a "Сообщения" tab. Omitted or 0 renders no badge.
    badge?: number
}

export function Tabs({
                         tabs,
                         defaultTab,
                         activeKey,
                         onChange,
                     }: {
    tabs: TabItem[]
    defaultTab?: string
    // Pass activeKey + onChange to let the parent control (and persist, e.g.
    // in the URL) which tab is active. Omit both to keep the old
    // uncontrolled behaviour.
    activeKey?: string
    onChange?: (key: string) => void
}) {
    const [internalActive, setInternalActive] = useState(defaultTab ?? tabs[0]?.key)
    const active = activeKey ?? internalActive

    const select = (key: string) => {
        setInternalActive(key)
        onChange?.(key)
    }

    return (
        <div>
            <div className="mb-4 flex gap-1 border-b border-slate-800">
                {tabs.map((tab) => (
                    <button
                        key={tab.key}
                        onClick={() => select(tab.key)}
                        className={clsx(
                            'flex items-center gap-2 border-b-2 px-4 py-2 text-sm font-semibold uppercase tracking-wide transition-colors',
                            active === tab.key
                                ? 'border-accent-600 text-white'
                                : 'border-transparent text-slate-500 hover:text-slate-300',
                        )}
                    >
                        {tab.label}
                        {!!tab.badge && (
                            <span className="flex h-5 min-w-5 items-center justify-center rounded-full bg-accent-600 px-1.5 text-[10px] font-bold normal-case tracking-normal text-white">
                {tab.badge > 99 ? '99+' : tab.badge}
              </span>
                        )}
                    </button>
                ))}
            </div>
            <div>{tabs.find((t) => t.key === active)?.content}</div>
        </div>
    )
}