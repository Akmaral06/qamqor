import { describe, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { PaginationMeta } from '../../api/types'
import { Pagination } from './Pagination'

function meta(overrides: Partial<PaginationMeta> = {}): PaginationMeta {
  return { page: 2, page_size: 20, total_items: 45, total_pages: 3, ...overrides }
}

describe('Pagination', () => {
  it('renders nothing when there is only one page (F7: no redundant controls)', () => {
    const { container } = render(<Pagination meta={meta({ page: 1, total_pages: 1 })} onPageChange={vi.fn()} />)
    expect(container).toBeEmptyDOMElement()
  })

  it('shows the current page, total pages and total item count', () => {
    render(<Pagination meta={meta()} onPageChange={vi.fn()} />)
    expect(screen.getByText(/Страница 2 из 3/)).toBeInTheDocument()
    expect(screen.getByText(/всего 45/)).toBeInTheDocument()
  })

  it('disables "Назад" on the first page and "Далее" on the last page', () => {
    const { rerender } = render(<Pagination meta={meta({ page: 1 })} onPageChange={vi.fn()} />)
    expect(screen.getByRole('button', { name: 'Назад' })).toBeDisabled()
    expect(screen.getByRole('button', { name: 'Далее' })).toBeEnabled()

    rerender(<Pagination meta={meta({ page: 3 })} onPageChange={vi.fn()} />)
    expect(screen.getByRole('button', { name: 'Назад' })).toBeEnabled()
    expect(screen.getByRole('button', { name: 'Далее' })).toBeDisabled()
  })

  it('calls onPageChange with the correct adjacent page number', async () => {
    const onPageChange = vi.fn()
    render(<Pagination meta={meta({ page: 2 })} onPageChange={onPageChange} />)

    await userEvent.click(screen.getByRole('button', { name: 'Далее' }))
    expect(onPageChange).toHaveBeenCalledWith(3)

    await userEvent.click(screen.getByRole('button', { name: 'Назад' }))
    expect(onPageChange).toHaveBeenCalledWith(1)
  })
})
