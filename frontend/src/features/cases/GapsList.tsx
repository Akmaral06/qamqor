import { useQuery } from '@tanstack/react-query'
import { getGaps } from '../../api/cases'
import { Spinner, ErrorState, Card } from '../../components/ui/Feedback'
import { ApiRequestError } from '../../api/client'

export function GapsList({ caseId }: { caseId: string }) {
  const { data, isLoading, isError, error, refetch } = useQuery({
    queryKey: ['gaps', caseId],
    queryFn: () => getGaps(caseId),
  })

  if (isLoading) return <Spinner label="Проверяем полноту дела…" />
  if (isError) return <ErrorState message={(error as ApiRequestError).message} onRetry={refetch} />

  const open = data?.filter((g) => !g.resolved) ?? []
  const resolved = data?.filter((g) => g.resolved) ?? []

  if (open.length === 0) {
    return (
      <Card accent="emerald" className="px-4 py-5 text-sm text-emerald-200">
        Все ожидаемые документы для этой категории дела загружены.
      </Card>
    )
  }

  return (
    <div className="space-y-2">
      <Card accent="amber" className="px-4 py-5">
        <p className="mb-1 text-sm font-medium text-amber-200">Чего не хватает (по мнению ИИ):</p>
        <ul className="list-inside list-disc space-y-0.5 text-sm text-amber-300/90">
          {open.map((g) => (
            <li key={g.id}>{g.description}</li>
          ))}
        </ul>
      </Card>
      {resolved.length > 0 && (
        <p className="text-xs text-slate-500">Уже закрыто: {resolved.map((g) => g.description).join('; ')}</p>
      )}
    </div>
  )
}
