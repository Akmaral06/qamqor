import type { ReactNode } from 'react'
import clsx from 'clsx'
import { InboxIcon } from './icons'

type Accent = 'brand' | 'slate' | 'amber' | 'emerald' | 'red' | 'accent'

const topBarClasses: Record<Accent, string> = {
    brand: 'bg-brand-500',
    slate: 'bg-slate-500',
    amber: 'bg-amber-500',
    emerald: 'bg-emerald-500',
    red: 'bg-red-600',
    accent: 'bg-accent-600',
}

/**
 * Dark card with a thin colored accent bar across the top - the signature
 * element of the "dark law-firm" visual language: near-black surface,
 * a hairline of color, bold content below. Pass `accent` to show the bar.
 */
export function Card({
                         className,
                         children,
                         accent,
                         hover,
                     }: {
    className?: string
    children: ReactNode
    accent?: Accent
    /** Adds the lift + border-highlight hover animation used by the card
     * grids on the landing page, for cards that act as clickable/interactive
     * tiles (case cards, article cards, inbox rows). */
    hover?: boolean
}) {
    return (
        <div
            className={clsx(
                'relative overflow-hidden rounded-lg border border-slate-700 bg-ink-800',
                hover && 'transition-all duration-300 hover:-translate-y-1 hover:border-accent-600 hover:shadow-lg hover:shadow-black/30',
                className,
            )}
        >
            {accent && <span className={clsx('absolute inset-x-0 top-0 h-[3px]', topBarClasses[accent])} />}
            {children}
        </div>
    )
}

const iconOutlineClasses: Record<Accent, string> = {
    brand: 'border-brand-500 text-brand-400 group-hover:border-brand-400',
    slate: 'border-slate-600 text-slate-400 group-hover:border-slate-500',
    amber: 'border-amber-600 text-amber-400 group-hover:border-amber-500',
    emerald: 'border-emerald-600 text-emerald-400 group-hover:border-emerald-500',
    red: 'border-red-600 text-red-400 group-hover:border-red-500',
    accent: 'border-slate-700 text-accent-500 group-hover:border-accent-600',
}

const ruleClasses: Record<Accent, string> = {
    brand: 'bg-brand-500',
    slate: 'bg-slate-500',
    amber: 'bg-amber-500',
    emerald: 'bg-emerald-500',
    red: 'bg-red-600',
    accent: 'bg-accent-600',
}

/**
 * Stat tile styled after the landing page's feature-card grid (a thin
 * accent rule, an outlined icon square, bold uppercase label) instead of a
 * flat colored icon chip - so the dashboards read as the same visual system
 * as the marketing page rather than a separate "admin panel" look.
 */
export function StatCard({
                             icon,
                             label,
                             value,
                             accent = 'accent',
                             className,
                         }: {
    icon?: ReactNode
    label: string
    value: number | string
    accent?: Accent
    className?: string
}) {
    return (
        <Card hover className={clsx('group p-5', className)}>
            <span className={clsx('block h-0.5 w-8 transition-all duration-300 group-hover:w-14', ruleClasses[accent])} />
            {icon && (
                <span
                    className={clsx(
                        'mt-4 flex h-10 w-10 items-center justify-center border transition-colors duration-300',
                        iconOutlineClasses[accent],
                    )}
                >
          <span className="h-5 w-5">{icon}</span>
        </span>
            )}
            <p className="mt-4 text-xs font-semibold uppercase tracking-wide text-slate-400">{label}</p>
            <p className="mt-1 text-2xl font-bold text-white">{value}</p>
        </Card>
    )
}

export function Spinner({ label = 'Загрузка…' }: { label?: string }) {
    return (
        <div className="flex items-center justify-center gap-2 py-10 text-sm text-slate-400">
            <span className="h-4 w-4 animate-spin rounded-full border-2 border-slate-700 border-t-accent-500" />
            {label}
        </div>
    )
}

export function ErrorState({ message, onRetry }: { message: string; onRetry?: () => void }) {
    return (
        <div className="flex flex-col items-center gap-3 rounded-lg border border-red-900 bg-red-950/60 px-6 py-8 text-center">
            <p className="text-sm text-red-200">{message}</p>
            {onRetry && (
                <button onClick={onRetry} className="text-sm font-medium text-red-200 underline">
                    Повторить попытку
                </button>
            )}
        </div>
    )
}

export function EmptyState({ title, hint, icon }: { title: string; hint?: string; icon?: ReactNode }) {
    return (
        <div className="flex flex-col items-center gap-2 rounded-lg border border-dashed border-slate-700 bg-ink-800/60 px-6 py-10 text-center">
      <span className="flex h-11 w-11 items-center justify-center rounded-lg border border-slate-600 bg-slate-800 text-slate-400">
        {icon ?? <InboxIcon className="h-5 w-5" />}
      </span>
            <p className="mt-1 text-sm font-medium text-slate-200">{title}</p>
            {hint && <p className="text-xs text-slate-500">{hint}</p>}
        </div>
    )
}

const statusStyles: Record<string, string> = {
    draft: 'border border-slate-600 bg-slate-800 text-slate-300',
    submitted: 'border border-amber-700 bg-amber-900/50 text-amber-300',
    in_review: 'border border-amber-700 bg-amber-900/50 text-amber-300',
    assigned: 'border border-brand-500 bg-brand-900/60 text-brand-200',
    in_progress: 'border border-brand-500 bg-brand-900/60 text-brand-200',
    resolved: 'border border-emerald-700 bg-emerald-900/50 text-emerald-300',
    closed: 'border border-slate-600 bg-slate-700 text-slate-300',
    new: 'border border-slate-600 bg-slate-800 text-slate-300',
    processing: 'border border-amber-700 bg-amber-900/50 text-amber-300',
    analyzed: 'border border-emerald-700 bg-emerald-900/50 text-emerald-300',
    error: 'border border-red-700 bg-red-900/50 text-red-300',
    open: 'border border-slate-600 bg-slate-800 text-slate-300',
    done: 'border border-emerald-700 bg-emerald-900/50 text-emerald-300',
}

const statusLabels: Record<string, string> = {
    draft: 'Черновик',
    submitted: 'Отправлено',
    in_review: 'На проверке ИИ',
    assigned: 'Назначено юристу',
    in_progress: 'В работе',
    resolved: 'Решено',
    closed: 'Закрыто',
    new: 'Новый',
    processing: 'Обработка',
    analyzed: 'Проанализирован',
    error: 'Ошибка',
    open: 'Открыта',
    done: 'Готово',
}

export function StatusBadge({ status }: { status: string }) {
    return (
        <span
            className={clsx(
                'inline-flex items-center rounded-lg px-2.5 py-0.5 text-xs font-medium uppercase tracking-wide',
                statusStyles[status] ?? 'border border-slate-600 bg-slate-800 text-slate-300',
            )}
        >
      {statusLabels[status] ?? status}
    </span>
    )
}