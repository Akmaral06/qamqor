import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Link } from 'react-router-dom'
import { listCases, type ListCasesParams } from '../../api/cases'
import { Spinner, ErrorState, EmptyState, Card, StatCard, StatusBadge } from '../../components/ui/Feedback'
import { Reveal } from '../../components/ui/Reveal'
import { Pagination } from '../../components/ui/Pagination'
import { Input, Select } from '../../components/ui/Field'
import { ApiRequestError } from '../../api/client'
import type { CaseStatus } from '../../api/types'
import { DocumentIcon, AlertIcon, FolderIcon, CheckCircleIcon, ScaleIcon } from '../../components/ui/icons'

const statusOptions: { value: CaseStatus | ''; label: string }[] = [
  { value: '', label: 'Все статусы' },
  { value: 'draft', label: 'Черновик' },
  { value: 'submitted', label: 'Отправлено' },
  { value: 'in_review', label: 'На проверке ИИ' },
  { value: 'assigned', label: 'Назначено юристу' },
  { value: 'in_progress', label: 'В работе' },
  { value: 'resolved', label: 'Решено' },
  { value: 'closed', label: 'Закрыто' },
]

export function CaseListTable({
                                basePath,
                                fixedParams,
                                emptyHint,
                                showClientColumn,
                              }: {
  basePath: string
  fixedParams?: Partial<ListCasesParams>
  emptyHint: string
  showClientColumn?: boolean
}) {
  const [page, setPage] = useState(1)
  const [search, setSearch] = useState('')
  const [status, setStatus] = useState<CaseStatus | ''>('')
  const [sort, setSort] = useState('-created_at')

  const params: ListCasesParams = {
    page,
    page_size: 10,
    sort,
    search: search || undefined,
    status: status || undefined,
    ...fixedParams,
  }

  const { data, isLoading, isError, error, refetch } = useQuery({
    queryKey: ['cases', params],
    queryFn: () => listCases(params),
  })

  const inProgressCount = data?.data.filter((c) => ['submitted', 'in_review', 'assigned', 'in_progress'].includes(c.status)).length ?? 0
  const resolvedCount = data?.data.filter((c) => ['resolved', 'closed'].includes(c.status)).length ?? 0
  const gapsCount = data?.data.filter((c) => c.open_gaps > 0).length ?? 0

  return (
      <div className="space-y-6">
        {data && data.meta.total_items > 0 && (
            <div className="grid gap-4 sm:grid-cols-3">
              <Reveal delay={0}>
                <StatCard icon={<ScaleIcon />} label="Всего дел" value={data.meta.total_items} accent="brand" />
              </Reveal>
              <Reveal delay={80}>
                <StatCard icon={<FolderIcon />} label="В работе" value={inProgressCount} accent="amber" />
              </Reveal>
              <Reveal delay={160}>
                <StatCard icon={<CheckCircleIcon />} label="Решено" value={resolvedCount} accent="emerald" />
              </Reveal>
            </div>
        )}

        <div className="flex flex-wrap items-end gap-3">
          <Input
              label="Поиск"
              placeholder="По названию, категории, описанию…"
              value={search}
              onChange={(e) => {
                setSearch(e.target.value)
                setPage(1)
              }}
              className="w-64"
          />
          {!fixedParams?.status && (
              <Select
                  label="Статус"
                  value={status}
                  onChange={(e) => {
                    setStatus(e.target.value as CaseStatus | '')
                    setPage(1)
                  }}
                  className="w-48"
              >
                {statusOptions.map((o) => (
                    <option key={o.value} value={o.value}>
                      {o.label}
                    </option>
                ))}
              </Select>
          )}
          <Select label="Сортировка" value={sort} onChange={(e) => setSort(e.target.value)} className="w-56">
            <option value="-created_at">Сначала новые</option>
            <option value="created_at">Сначала старые</option>
            <option value="-updated_at">По обновлению</option>
            <option value="title">По названию (А-Я)</option>
          </Select>
        </div>

        {isLoading && <Spinner label="Загружаем дела…" />}
        {isError && <ErrorState message={(error as ApiRequestError).message} onRetry={refetch} />}
        {data && data.data.length === 0 && (
            <EmptyState title="Дел не найдено" hint={emptyHint} icon={<FolderIcon className="h-5 w-5" />} />
        )}

        {data && data.data.length > 0 && (
            <>
              <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
                {data.data.map((c, i) => (
                    <Reveal key={c.id} delay={(i % 6) * 70}>
                      <Link to={`${basePath}/${c.id}`} className="group block h-full">
                        <Card hover className="flex h-full flex-col gap-4 p-5">
                          <span className="block h-0.5 w-8 bg-accent-600 transition-all duration-300 group-hover:w-14" />
                          <div className="flex items-start justify-between gap-3">
                    <span className="flex h-10 w-10 shrink-0 items-center justify-center border border-slate-700 text-accent-500 transition-colors duration-300 group-hover:border-accent-600">
                      <FolderIcon className="h-5 w-5" />
                    </span>
                            <StatusBadge status={c.status} />
                          </div>

                          <div className="min-w-0 flex-1">
                            <p className="truncate text-base font-bold uppercase tracking-wide text-slate-100 group-hover:text-white">
                              {c.title}
                            </p>
                            <p className="mt-1 truncate text-xs text-slate-500">
                              {c.category}
                              {showClientColumn && <> · {c.client_name}</>}
                              {c.lawyer_name && <> · юрист: {c.lawyer_name}</>}
                            </p>
                          </div>

                          <div className="flex items-center gap-4 border-t border-slate-800 pt-3 text-xs text-slate-400">
                    <span className="flex items-center gap-1">
                      <DocumentIcon className="h-3.5 w-3.5" />
                      {c.doc_count} документ(ов)
                    </span>
                            {c.open_gaps > 0 && (
                                <span className="flex items-center gap-1 text-amber-400">
                        <AlertIcon className="h-3.5 w-3.5" />
                                  {c.open_gaps} пробел(ов)
                      </span>
                            )}
                          </div>
                        </Card>
                      </Link>
                    </Reveal>
                ))}
              </div>
              {gapsCount > 0 && (
                  <p className="text-xs text-slate-500">
                    {gapsCount} {gapsCount === 1 ? 'дело требует' : 'дел требуют'} дополнительных документов.
                  </p>
              )}
              <Card className="p-2">
                <Pagination meta={data.meta} onPageChange={setPage} />
              </Card>
            </>
        )}
      </div>
  )
}