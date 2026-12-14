import { type InputHTMLAttributes, type ReactNode, type SelectHTMLAttributes, type TextareaHTMLAttributes, forwardRef } from 'react'
import clsx from 'clsx'

function FieldWrapper({ label, error, children }: { label?: string; error?: string; children: ReactNode }) {
    return (
        <label className="block">
            {label && (
                <span className="mb-1.5 block text-xs font-semibold uppercase tracking-wide text-slate-400">{label}</span>
            )}
            {children}
            {error && <span className="mt-1 block text-xs text-red-400">{error}</span>}
        </label>
    )
}

// Dark, boxed field style shared by Input/Textarea/Select - a separate
// "box" sitting on the page's dark surface (not a white input), with a
// thicker red ring on focus, matching the reference design's login form.
const fieldClasses =
    'w-full rounded-lg border bg-ink-900 px-3.5 py-2.5 text-sm text-slate-100 outline-none transition-colors placeholder:text-slate-600 focus:border-accent-600 focus:ring-2 focus:ring-accent-600/50'

interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
    label?: string
    error?: string
}

export const Input = forwardRef<HTMLInputElement, InputProps>(({ label, error, className, ...props }, ref) => (
    <FieldWrapper label={label} error={error}>
        <input
            ref={ref}
            className={clsx(fieldClasses, error ? 'border-red-500' : 'border-slate-700', className)}
            {...props}
        />
    </FieldWrapper>
))
Input.displayName = 'Input'

interface TextareaProps extends TextareaHTMLAttributes<HTMLTextAreaElement> {
    label?: string
    error?: string
}

export const Textarea = forwardRef<HTMLTextAreaElement, TextareaProps>(
    ({ label, error, className, ...props }, ref) => (
        <FieldWrapper label={label} error={error}>
      <textarea
          ref={ref}
          className={clsx(fieldClasses, error ? 'border-red-500' : 'border-slate-700', className)}
          {...props}
      />
        </FieldWrapper>
    ),
)
Textarea.displayName = 'Textarea'

interface SelectProps extends SelectHTMLAttributes<HTMLSelectElement> {
    label?: string
    error?: string
}

export const Select = forwardRef<HTMLSelectElement, SelectProps>(
    ({ label, error, className, children, ...props }, ref) => (
        <FieldWrapper label={label} error={error}>
            <select
                ref={ref}
                className={clsx(fieldClasses, 'cursor-pointer', error ? 'border-red-500' : 'border-slate-700', className)}
                {...props}
            >
                {children}
            </select>
        </FieldWrapper>
    ),
)
Select.displayName = 'Select'