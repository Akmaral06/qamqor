import type { ComponentType, ReactNode, SVGProps } from 'react'

/**
 * A full-width dark banner used at the top of the main dashboard pages -
 * small uppercase eyebrow label, a big bold uppercase headline with a short
 * red accent rule underneath, and a flat geometric pattern in the corner.
 * Modeled on dark law-firm marketing sites: near-black surface, a hairline
 * of red, strong condensed typography. Matches the landing page's hero: an
 * optional background photo (faded behind a dark gradient so text stays
 * fully readable) and the same fade-in-left entrance animation.
 */
export function PageBanner({
                               icon: Icon,
                               eyebrow,
                               title,
                               subtitle,
                               action,
                               image,
                           }: {
    icon: ComponentType<SVGProps<SVGSVGElement>>
    eyebrow?: string
    title: string
    subtitle: string
    action?: ReactNode
    /** Optional Unsplash (or other) photo URL shown faded behind the banner,
     * same treatment as the landing hero's split photo. */
    image?: string
}) {
    return (
        <div
            className="relative overflow-hidden rounded-lg border border-slate-800 bg-ink-800 bg-cover bg-center px-6 py-7 text-white sm:px-8"
            style={
                image
                    ? {
                        backgroundImage: `linear-gradient(100deg, rgba(17,23,34,0.96) 0%, rgba(17,23,34,0.88) 55%, rgba(17,23,34,0.55) 100%), url('${image}')`,
                    }
                    : undefined
            }
        >
            <span className="absolute inset-x-0 top-0 h-[3px] bg-accent-600" />
            <div className="animate-fade-in-left flex flex-wrap items-end justify-between gap-6">
                <div className="flex items-start gap-4">
          <span className="flex h-12 w-12 shrink-0 items-center justify-center rounded-lg bg-accent-600 text-white">
            <Icon className="h-6 w-6" />
          </span>
                    <div>
                        {eyebrow && <p className="text-xs font-semibold uppercase tracking-[0.2em] text-slate-400">{eyebrow}</p>}
                        <h1 className="mt-1 text-2xl font-bold uppercase tracking-wide sm:text-3xl">{title}</h1>
                        <span className="mt-3 block h-0.5 w-12 bg-accent-600" />
                        <p className="mt-3 max-w-xl text-sm text-slate-400">{subtitle}</p>
                    </div>
                </div>
                {action && <div className="shrink-0">{action}</div>}
            </div>
        </div>
    )
}