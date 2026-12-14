import type { SVGProps } from 'react'

/**
 * A small set of hand-drawn, single-weight line icons used across the app
 * (stat cards, empty states, list rows). Kept deliberately plain and
 * geometric to match the strict/corporate visual language - no filled
 * shapes, no color by default, just currentColor strokes.
 */
type IconProps = SVGProps<SVGSVGElement>

const base = {
    viewBox: '0 0 24 24',
    fill: 'none',
    stroke: 'currentColor',
    strokeWidth: 1.5,
    strokeLinecap: 'round' as const,
    strokeLinejoin: 'round' as const,
}

export function FolderIcon(props: IconProps) {
    return (
        <svg {...base} {...props}>
            <path d="M3.5 6.5a1 1 0 0 1 1-1h4.3l1.6 2H19a1 1 0 0 1 1 1v9a1 1 0 0 1-1 1H4.5a1 1 0 0 1-1-1v-10Z" />
        </svg>
    )
}

export function UsersIcon(props: IconProps) {
    return (
        <svg {...base} {...props}>
            <circle cx="9" cy="8" r="3" />
            <path d="M3.5 19c0-2.8 2.5-4.5 5.5-4.5s5.5 1.7 5.5 4.5" />
            <circle cx="17" cy="8.5" r="2.4" />
            <path d="M15.5 14.8c2.3.3 4 1.8 4 4.2" />
        </svg>
    )
}

export function ScaleIcon(props: IconProps) {
    return (
        <svg {...base} {...props}>
            <path d="M12 3v18" />
            <path d="M7 7h10" />
            <path d="M12 3 3.5 7l3 7a4 4 0 0 0 7 0l3-7Z" />
            <path d="M12 3 20.5 7l-3 7" />
        </svg>
    )
}

export function DocumentIcon(props: IconProps) {
    return (
        <svg {...base} {...props}>
            <path d="M7 3.5h7l4 4V20a1 1 0 0 1-1 1H7a1 1 0 0 1-1-1V4.5a1 1 0 0 1 1-1Z" />
            <path d="M14 3.5V8h4" />
            <path d="M9 13h6M9 16.5h6" />
        </svg>
    )
}

export function AlertIcon(props: IconProps) {
    return (
        <svg {...base} {...props}>
            <path d="M12 4 3 20h18L12 4Z" />
            <path d="M12 10.5v4" />
            <path d="M12 17.2v.1" />
        </svg>
    )
}

export function InboxIcon(props: IconProps) {
    return (
        <svg {...base} {...props}>
            <path d="M4 12h4.2l1.4 2.4h4.8L15.8 12H20" />
            <path d="M4 12 5.6 5a1 1 0 0 1 1-.8h10.8a1 1 0 0 1 1 .8L20 12v6a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1v-6Z" />
        </svg>
    )
}

export function CheckCircleIcon(props: IconProps) {
    return (
        <svg {...base} {...props}>
            <circle cx="12" cy="12" r="8.5" />
            <path d="m8.3 12.3 2.4 2.4 5-5" />
        </svg>
    )
}

export function ShieldIcon(props: IconProps) {
    return (
        <svg {...base} {...props}>
            <path d="M12 3.5 5 6v6c0 4.2 2.9 7 7 8.5 4.1-1.5 7-4.3 7-8.5V6l-7-2.5Z" />
            <path d="m9.3 12.2 2 2 3.4-3.6" />
        </svg>
    )
}

export function ChatIcon(props: IconProps) {
    return (
        <svg {...base} {...props}>
            <path d="M4 5.5h16v10H9.5L5 19v-3.5H4V5.5Z" />
            <path d="M8 9.5h8M8 12.5h5" />
        </svg>
    )
}

export function ClockIcon(props: IconProps) {
    return (
        <svg {...base} {...props}>
            <circle cx="12" cy="12" r="8.5" />
            <path d="M12 7.5V12l3 2" />
        </svg>
    )
}

export function BookIcon(props: IconProps) {
    return (
        <svg {...base} {...props}>
            <path d="M4 5.3c2-.8 5-.8 7 .4v13c-2-1.2-5-1.2-7-.4V5.3Z" />
            <path d="M20 5.3c-2-.8-5-.8-7 .4v13c2-1.2 5-1.2 7-.4V5.3Z" />
        </svg>
    )
}

export function ArrowRightIcon(props: IconProps) {
    return (
        <svg {...base} {...props}>
            <path d="M4.5 12h15" />
            <path d="M13 6.5 19.5 12 13 17.5" />
        </svg>
    )
}