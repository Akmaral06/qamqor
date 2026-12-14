import { useEffect, useRef, useState } from 'react'

/**
 * Tracks whether an element has scrolled into view, once. Used to drive the
 * fade-up-on-scroll animation on the landing page without pulling in an
 * animation library - a plain IntersectionObserver is enough for a one-shot
 * reveal and keeps the bundle small.
 */
export function useReveal<T extends HTMLElement>(options?: IntersectionObserverInit) {
    const ref = useRef<T | null>(null)
    const [visible, setVisible] = useState(false)

    useEffect(() => {
        const el = ref.current
        if (!el) return
        // If IntersectionObserver is unavailable for some reason, just show
        // the content immediately rather than leaving it permanently hidden.
        if (typeof IntersectionObserver === 'undefined') {
            setVisible(true)
            return
        }
        const observer = new IntersectionObserver(
            ([entry]) => {
                if (entry.isIntersecting) {
                    setVisible(true)
                    observer.disconnect()
                }
            },
            { threshold: 0.15, rootMargin: '0px 0px -40px 0px', ...options },
        )
        observer.observe(el)
        return () => observer.disconnect()
    }, [])

    return { ref, visible }
}