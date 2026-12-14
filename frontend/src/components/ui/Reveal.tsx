import { type ReactNode } from 'react'
import clsx from 'clsx'
import { useReveal } from '../../hooks/useReveal'

/**
 * Fade-up-on-scroll wrapper, shared across the landing page and every
 * authenticated dashboard page so the whole app animates consistently
 * instead of only the marketing page. Purely CSS transitions driven by
 * IntersectionObserver (see useReveal) - no animation library needed.
 *
 * `as` is intentionally limited to plain DOM tags (not custom components
 * like Card): useReveal attaches its ref directly to the rendered element,
 * and a non-forwardRef component would silently drop that ref, leaving the
 * content permanently invisible. To animate a Card, wrap it in <Reveal>
 * instead of passing it as `as`.
 */
export function Reveal({
                           children,
                           delay = 0,
                           className,
                           as: As = 'div',
                       }: {
    children: ReactNode
    delay?: number
    className?: string
    as?: 'div' | 'li' | 'section' | 'article'
}) {
    const { ref, visible } = useReveal<HTMLDivElement>()
    return (
        <As
            ref={ref as never}
            className={clsx(
                'transition-all duration-700 ease-out',
                visible ? 'translate-y-0 opacity-100' : 'translate-y-8 opacity-0',
                className,
            )}
            style={{ transitionDelay: `${delay}ms` }}
        >
            {children}
        </As>
    )
}