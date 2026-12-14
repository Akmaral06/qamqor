import { type ButtonHTMLAttributes, forwardRef } from 'react'
import clsx from 'clsx'

type Variant = 'primary' | 'secondary' | 'ghost' | 'danger' | 'inverse'

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
    variant?: Variant
    loading?: boolean
}

const variantClasses: Record<Variant, string> = {
    primary: 'bg-accent-600 text-white border border-accent-600 hover:bg-accent-700 disabled:bg-accent-900 disabled:border-accent-900 disabled:text-slate-400',
    secondary: 'bg-transparent text-slate-200 border border-slate-600 hover:border-accent-500 hover:text-accent-400',
    ghost: 'bg-transparent text-slate-300 border border-transparent hover:bg-white/5 hover:text-white',
    danger: 'bg-red-800 text-white border border-red-800 hover:bg-red-900 disabled:bg-red-950 disabled:border-red-950',
    // For use on light surfaces (e.g. white cards sitting on the dark page) -
    // a dedicated variant instead of overriding primary's classes via
    // `className`, which caused conflicting bg/text utilities to fight for
    // specificity and made the label invisible.
    inverse: 'bg-white text-ink-900 border border-white hover:bg-slate-100',
}

export const Button = forwardRef<HTMLButtonElement, ButtonProps>(
    ({ className, variant = 'primary', loading, disabled, children, ...props }, ref) => (
        <button
            ref={ref}
            disabled={disabled || loading}
            className={clsx(
                'inline-flex items-center justify-center gap-2 rounded-lg px-4 py-2 text-sm font-semibold uppercase tracking-wide',
                'transition-colors duration-150 disabled:cursor-not-allowed',
                'focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-accent-500 focus-visible:ring-offset-1 focus-visible:ring-offset-ink-900',
                variantClasses[variant],
                className,
            )}
            {...props}
        >
            {loading && (
                <span className="h-3.5 w-3.5 animate-spin rounded-full border-2 border-current border-t-transparent" />
            )}
            {children}
        </button>
    ),
)
Button.displayName = 'Button'