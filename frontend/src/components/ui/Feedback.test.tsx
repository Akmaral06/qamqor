import { describe, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { EmptyState, ErrorState, Spinner, StatusBadge } from './Feedback'

describe('Spinner', () => {
  it('shows a default loading label', () => {
    render(<Spinner />)
    expect(screen.getByText('Загрузка…')).toBeInTheDocument()
  })

  it('accepts a custom label', () => {
    render(<Spinner label="Сохраняем изменения…" />)
    expect(screen.getByText('Сохраняем изменения…')).toBeInTheDocument()
  })
})

describe('ErrorState', () => {
  it('shows the message and, when provided, a working retry button', async () => {
    const onRetry = vi.fn()
    render(<ErrorState message="Не удалось загрузить дела" onRetry={onRetry} />)

    expect(screen.getByText('Не удалось загрузить дела')).toBeInTheDocument()
    await userEvent.click(screen.getByText('Повторить попытку'))
    expect(onRetry).toHaveBeenCalledTimes(1)
  })

  it('omits the retry button when onRetry is not provided', () => {
    render(<ErrorState message="Ошибка" />)
    expect(screen.queryByText('Повторить попытку')).not.toBeInTheDocument()
  })
})

describe('EmptyState', () => {
  it('shows the title and optional hint', () => {
    render(<EmptyState title="Дел пока нет" hint="Создайте первое обращение" />)
    expect(screen.getByText('Дел пока нет')).toBeInTheDocument()
    expect(screen.getByText('Создайте первое обращение')).toBeInTheDocument()
  })
})

describe('StatusBadge', () => {
  it('renders a known status with its Russian label', () => {
    render(<StatusBadge status="resolved" />)
    expect(screen.getByText('Решено')).toBeInTheDocument()
  })

  it('falls back to the raw status string for an unknown value', () => {
    render(<StatusBadge status="some_future_status" />)
    expect(screen.getByText('some_future_status')).toBeInTheDocument()
  })
})
