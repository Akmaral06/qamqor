import type { PaginationMeta } from '../../api/types'
import { Button } from './Button'

export function Pagination({ meta, onPageChange }: { meta: PaginationMeta; onPageChange: (page: number) => void }) {
  if (meta.total_pages <= 1) return null
  return (
    <div className="flex items-center justify-between border-t border-slate-800 px-4 py-3 text-sm text-slate-400">
      <span>
        Страница {meta.page} из {meta.total_pages} · всего {meta.total_items}
      </span>
      <div className="flex gap-2">
        <Button variant="secondary" disabled={meta.page <= 1} onClick={() => onPageChange(meta.page - 1)}>
          Назад
        </Button>
        <Button
          variant="secondary"
          disabled={meta.page >= meta.total_pages}
          onClick={() => onPageChange(meta.page + 1)}
        >
          Далее
        </Button>
      </div>
    </div>
  )
}
